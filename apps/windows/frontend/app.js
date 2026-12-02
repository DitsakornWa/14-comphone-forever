let files = [];

const pickBtn = document.getElementById("pick");
const startBtn = document.getElementById("start");
const stopBtn = document.getElementById("stop");
const picked = document.getElementById("picked");
const idle = document.getElementById("idle");
const active = document.getElementById("active");
const warn = document.getElementById("warn");
const internet = document.getElementById("internet");
const tunnelHint = document.getElementById("tunnel-hint");

function shownCode(code) {
  const plain = String(code || "").toUpperCase().replace(/-/g, "");
  return plain.length === 4 ? plain.slice(0, 2) + "-" + plain.slice(2) : plain;
}

function typeableAddress(url) {
  return String(url || "").replace(/^http:\/\//, "");
}

function renderPicked() {
  picked.innerHTML = files.map((f) => `<li>${f.split(/[/\\\\]/).pop()}</li>`).join("");
  startBtn.disabled = files.length === 0;
}

async function refreshTunnelHint() {
  try {
    const ok = await window.go.main.App.TunnelAvailable();
    tunnelHint.textContent = ok
      ? "Internet link starts on. Clear the box only when the phone has joined a network that can open a local address."
      : "Internet link is not available. Install cloudflared, or clear the box only when the phone has joined this network.";
  } catch (e) {
    tunnelHint.textContent = "";
  }
}

pickBtn.onclick = async () => {
  try {
    const result = await window.go.main.App.PickFiles();
    if (result && result.length) {
      files = result;
      renderPicked();
    }
  } catch (e) {
    console.error(e);
  }
};

startBtn.onclick = async () => {
  const ssidInput = document.getElementById("ssid");
  let ssid = ssidInput.value || "";
  if (!ssid) {
    try {
      ssid = (await window.go.main.App.CurrentSSID()) || "";
      if (ssid) ssidInput.value = ssid;
    } catch (e) {
      ssid = "";
    }
  }
  const useNet = internet.checked;
  startBtn.disabled = true;
  startBtn.textContent = useNet ? "Starting tunnel…" : "Starting…";
  try {
    const res = await window.go.main.App.StartSession(files, ssid, useNet);
    if (res.warnCampus) {
      warn.textContent =
        "This looks like campus Wi‑Fi (e.g. ChulaWiFi). Direct phone↔PC is often blocked — enable Internet link or use hotspot.";
      warn.hidden = false;
    } else if (res.warnPublic) {
      warn.textContent =
        "This Wi‑Fi looks public or guest-like. Prefer a hotspot you control if you are unsure.";
      warn.hidden = false;
    } else {
      warn.hidden = true;
    }
    document.getElementById("code").textContent = shownCode(res.joinCode);
    document.getElementById("url").textContent = res.typeableUrl || typeableAddress(res.primaryUrl);
    document.getElementById("meta").textContent =
      `Port ${res.port} · expires ${res.expiresAt}` +
      (res.primaryUrl.includes("comphone.local") ? " · alias comphone.local" : "") +
      (res.firewallOk || useNet ? "" : " · firewall rule may need Admin");
    const tip = document.getElementById("tip");
    if (res.reachabilityTip) {
      tip.textContent = res.reachabilityTip;
      tip.hidden = false;
    } else {
      tip.hidden = true;
    }
    const alt = document.getElementById("alt-urls");
    alt.innerHTML = "";
    (res.urls || []).forEach((u) => {
      if (u === res.primaryUrl) return;
      const li = document.createElement("li");
      li.textContent = typeableAddress(u);
      alt.appendChild(li);
    });
    const box = document.getElementById("install-box");
    const w = document.getElementById("inst-win");
    const a = document.getElementById("inst-and");
    let any = false;
    if (res.installWindows) {
      w.href = res.installWindows;
      w.hidden = false;
      any = true;
    } else {
      w.hidden = true;
    }
    if (res.installAndroid) {
      a.href = res.installAndroid;
      a.hidden = false;
      any = true;
    } else {
      a.hidden = true;
    }
    box.hidden = !any;
    const qr = await window.go.main.App.QRDataURL(res.primaryUrl);
    document.getElementById("qr").src = qr;
    idle.hidden = true;
    active.hidden = false;
  } catch (e) {
    alert(String(e));
  } finally {
    startBtn.disabled = files.length === 0;
    startBtn.textContent = "Start session";
  }
};

stopBtn.onclick = async () => {
  await window.go.main.App.StopSession();
  active.hidden = true;
  idle.hidden = false;
  warn.hidden = true;
};

refreshTunnelHint();

const scanBtn = document.getElementById("scan");
const camera = document.getElementById("camera");
const scanStatus = document.getElementById("scan-status");
const scanCanvas = document.getElementById("scan-canvas");
let cameraStream = null;
let cameraToken = 0;
let scanTimer = null;
let scanBusy = false;
let openedURL = "";

function releaseCameraTracks() {
  if (scanTimer) {
    clearInterval(scanTimer);
    scanTimer = null;
  }
  if (cameraStream) {
    cameraStream.getTracks().forEach((track) => track.stop());
    cameraStream = null;
  }
  if (camera) {
    camera.pause();
    camera.srcObject = null;
    camera.hidden = true;
  }
}

function stopCamera() {
  cameraToken += 1;
  scanBusy = false;
  openedURL = "";
  releaseCameraTracks();
  if (scanBtn) {
    scanBtn.textContent = "Scan QR with camera";
    scanBtn.classList.remove("on");
  }
}

function bytesToBase64(bytes) {
  let binary = "";
  const chunk = 0x8000;
  for (let i = 0; i < bytes.length; i += chunk) {
    binary += String.fromCharCode.apply(null, bytes.subarray(i, i + chunk));
  }
  return btoa(binary);
}

async function scanFrame() {
  if (!cameraStream || scanBusy || camera.readyState < 2) return;
  const token = cameraToken;
  scanBusy = true;
  try {
    const width = camera.videoWidth || 640;
    const height = camera.videoHeight || 480;
    scanCanvas.width = width;
    scanCanvas.height = height;
    scanCanvas.getContext("2d").drawImage(camera, 0, 0, width, height);
    const blob = await new Promise((resolve) => scanCanvas.toBlob(resolve, "image/jpeg", 0.7));
    if (!blob || token !== cameraToken) return;
    const bytes = new Uint8Array(await blob.arrayBuffer());
    if (token !== cameraToken) return;
    if (!window.go || !window.go.main || !window.go.main.App) return;
    const text = await window.go.main.App.ScanQR(bytesToBase64(bytes));
    if (token !== cameraToken || !text) return;
    scanStatus.textContent = text;
    if (/^https?:\/\//i.test(text) && text !== openedURL) {
      openedURL = text;
      await window.go.main.App.OpenURL(text);
      if (token === cameraToken) scanStatus.textContent = "Opened " + text;
    }
  } catch (e) {
    if (token === cameraToken) scanStatus.textContent = String(e);
  } finally {
    scanBusy = false;
  }
}

function rankCameras(devices) {
  const cams = devices.filter((d) => d.kind === "videoinput");
  const virtualRe = /eos webcam|virtual|obs|snap camera|droidcam|iriun|manycam|epoccam|nvidia broadcast/i;
  const real = [];
  const virtual = [];
  const unlabeled = [];
  cams.forEach((cam) => {
    if (!cam.label) unlabeled.push(cam);
    else if (virtualRe.test(cam.label)) virtual.push(cam);
    else real.push(cam);
  });
  const preferred = real.filter((d) => /user facing|integrated|built-in|builtin/i.test(d.label));
  const otherReal = real.filter((d) => preferred.indexOf(d) < 0);
  return preferred.concat(otherReal, unlabeled, virtual);
}

function cameraErrorText(e) {
  const name = e && e.name;
  if (name === "NotFoundError" || name === "DevicesNotFoundError") return "No webcam camera was found.";
  if (name === "NotAllowedError" || name === "PermissionDeniedError") return "The camera permission was blocked.";
  if (name === "NotReadableError") return "The webcam camera is in use by another program.";
  return "The webcam camera could not be started.";
}

function frameIsDark() {
  const width = camera.videoWidth || 0;
  const height = camera.videoHeight || 0;
  if (!width || !height) return true;
  scanCanvas.width = 32;
  scanCanvas.height = 32;
  const ctx = scanCanvas.getContext("2d");
  ctx.drawImage(camera, 0, 0, 32, 32);
  const data = ctx.getImageData(0, 0, 32, 32).data;
  let lit = 0;
  for (let i = 0; i < data.length; i += 16) {
    if (data[i] + data[i + 1] + data[i + 2] > 48) lit += 1;
  }
  return lit < 3;
}

async function openCameraStream(deviceId) {
  const video = deviceId ? { deviceId: { exact: deviceId } } : true;
  return navigator.mediaDevices.getUserMedia({ audio: false, video });
}

async function startCamera() {
  const token = cameraToken + 1;
  cameraToken = token;
  releaseCameraTracks();
  openedURL = "";
  scanBtn.textContent = "Stop camera";
  scanBtn.classList.add("on");
  if (!navigator.mediaDevices || !navigator.mediaDevices.getUserMedia) {
    stopCamera();
    scanStatus.textContent = "This window cannot use a webcam camera.";
    return;
  }
  let cams = [];
  try {
    cams = rankCameras(await navigator.mediaDevices.enumerateDevices());
    if (!cams.some((cam) => cam.label)) {
      const warmup = await openCameraStream("");
      warmup.getTracks().forEach((track) => track.stop());
      if (token !== cameraToken) return;
      cams = rankCameras(await navigator.mediaDevices.enumerateDevices());
    }
  } catch (e) {
    if (token === cameraToken) {
      stopCamera();
      scanStatus.textContent = cameraErrorText(e);
    }
    return;
  }
  if (!cams.length) {
    stopCamera();
    scanStatus.textContent = "No webcam camera was found.";
    return;
  }
  let lastError = "The webcam camera could not be started.";
  for (let i = 0; i < cams.length; i += 1) {
    if (token !== cameraToken) return;
    const cam = cams[i];
    let stream;
    try {
      stream = await openCameraStream(cam.deviceId);
    } catch (e) {
      lastError = cameraErrorText(e);
      continue;
    }
    if (token !== cameraToken) {
      stream.getTracks().forEach((track) => track.stop());
      return;
    }
    releaseCameraTracks();
    cameraToken = token;
    cameraStream = stream;
    camera.srcObject = stream;
    camera.hidden = false;
    try {
      await camera.play();
    } catch (e) {
      stream.getTracks().forEach((track) => track.stop());
      cameraStream = null;
      lastError = "The webcam picture could not be shown.";
      continue;
    }
    await new Promise((resolve) => setTimeout(resolve, 700));
    if (token !== cameraToken) return;
    const label = cam.label || stream.getVideoTracks()[0].label || "webcam";
    const dark = frameIsDark();
    const more = i < cams.length - 1;
    if (dark && more && /eos webcam|virtual/i.test(label)) {
      stream.getTracks().forEach((track) => track.stop());
      cameraStream = null;
      camera.srcObject = null;
      continue;
    }
    scanBtn.textContent = "Stop camera";
    scanBtn.classList.add("on");
    scanStatus.textContent = dark
      ? "Camera on (" + label + "), but the picture is dark."
      : "Camera on: " + label;
    scanTimer = setInterval(scanFrame, 400);
    return;
  }
  if (token === cameraToken) {
    stopCamera();
    scanStatus.textContent = lastError;
  }
}

scanBtn.onclick = () => {
  if (scanBtn.classList.contains("on")) stopCamera();
  else startCamera();
};

window.addEventListener("pagehide", () => stopCamera());

async function showGithubUpdate() {
  const github = document.getElementById("github");
  const update = document.getElementById("update");
  const button = document.getElementById("update-now");
  try {
    const page = await window.go.main.App.GithubPage();
    github.textContent = page;
    github.onclick = () => window.go.main.App.OpenURL(page);
    const status = await window.go.main.App.CheckUpdate();
    update.textContent = status.message || "";
    if (status.available) {
      button.hidden = false;
      button.onclick = async () => {
        button.disabled = true;
        button.textContent = "Downloading…";
        try {
          await window.go.main.App.ApplyUpdate();
        } catch (e) {
          update.textContent = "The download did not finish.";
          button.disabled = false;
          button.textContent = "Download update";
        }
      };
    }
  } catch (e) {
    update.textContent = "The update check could not reach GitHub.";
  }
}

showGithubUpdate();
