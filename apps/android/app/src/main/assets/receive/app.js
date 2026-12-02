/* ComPhone receive page — browser downloads use proof-gated plaintext.

   Chrome/Android block WebCrypto (crypto.subtle) on plain http:// LAN URLs,

   so client-side AES decrypt cannot work there. Native apps still use /enc. */



function downloadBytes(name, data) {

  const blob = new Blob([data]);

  const a = document.createElement("a");

  a.href = URL.createObjectURL(blob);

  a.download = name;

  a.click();

  URL.revokeObjectURL(a.href);

}



function fmtSize(n) {

  if (n < 1024) return n + " B";

  if (n < 1048576) return (n / 1024).toFixed(1) + " KB";

  return (n / 1048576).toFixed(1) + " MB";

}



function friendlyFetchError(e) {

  const msg = e && e.message ? e.message : String(e);

  if (msg === "Failed to fetch") {

    return "Cannot reach the sender. Open the URL shown on the phone (not localhost), use the same Wi‑Fi or hotspot, and allow ComPhone through the phone firewall if prompted.";

  }

  return msg;

}



function codeFromLocation() {
  const q = new URLSearchParams(location.search).get("code");
  if (q) return q.trim().toUpperCase().replace(/-/g, "");
  const seg = location.pathname.replace(/^\/+|\/+$/g, "").split("/")[0] || "";
  if (/^[A-HJ-NP-Z2-9]{6}$/i.test(seg)) return seg.toUpperCase();
  return "";
}

let state = { code: "", proof: "" };



const joinBtn = document.getElementById("join-btn");

const codeInput = document.getElementById("code");

const joinErr = document.getElementById("join-err");

const joinPanel = document.getElementById("join-panel");

const filesPanel = document.getElementById("files-panel");

const fileList = document.getElementById("file-list");

const statusEl = document.getElementById("status");

const zipBtn = document.getElementById("zip-btn");



async function join() {

  joinErr.hidden = true;

  const code = codeInput.value.trim().toUpperCase().replace(/-/g, "");

  if (!code) {

    joinErr.textContent = "Enter the join code shown on the sender.";

    joinErr.hidden = false;

    return;

  }

  joinBtn.disabled = true;

  try {

    const res = await fetch("/api/join", {

      method: "POST",

      headers: { "Content-Type": "application/json" },

      body: JSON.stringify({ code }),

    });

    const data = await res.json().catch(() => ({}));

    if (!res.ok) throw new Error(data.error || "join failed");

    state = { code, proof: data.proof };

    await loadFiles();

    joinPanel.hidden = true;

    filesPanel.hidden = false;

    await loadInstall();

  } catch (e) {

    joinErr.textContent = friendlyFetchError(e);

    joinErr.hidden = false;

  } finally {

    joinBtn.disabled = false;

  }

}



async function loadFiles() {

  const res = await fetch("/api/files", {

    headers: { "X-Join-Proof": state.proof },

  });

  const data = await res.json().catch(() => ({}));

  if (!res.ok) throw new Error(data.error || "files failed");

  fileList.innerHTML = "";

  for (const f of data.files) {

    const li = document.createElement("li");

    const left = document.createElement("div");

    left.innerHTML = `<div>${escapeHtml(f.name)}</div><div class="meta">${fmtSize(f.size)}</div>`;

    const btn = document.createElement("button");

    btn.type = "button";

    btn.textContent = "Download";

    btn.onclick = () => downloadFile(f);

    li.appendChild(left);

    li.appendChild(btn);

    fileList.appendChild(li);

  }

}



function escapeHtml(s) {

  return s.replace(/[&<>"']/g, (c) => ({

    "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;",

  })[c]);

}



async function downloadFile(f) {

  statusEl.textContent = "Downloading " + f.name + "…";

  const res = await fetch("/api/files/" + encodeURIComponent(f.id) + "?plain=1", {

    headers: { "X-Join-Proof": state.proof },

  });

  if (!res.ok) {

    statusEl.textContent = "Download failed";

    return;

  }

  const buf = await res.arrayBuffer();

  downloadBytes(f.name, buf);

  statusEl.textContent = "Saved " + f.name;

}



async function downloadZip() {

  statusEl.textContent = "Building zip…";

  const res = await fetch("/api/zip?plain=1", {

    headers: { "X-Join-Proof": state.proof },

  });

  if (!res.ok) {

    statusEl.textContent = "Zip failed";

    return;

  }

  const buf = await res.arrayBuffer();

  downloadBytes("comphone-files.zip", buf);

  statusEl.textContent = "Saved zip";

}



async function loadInstall() {

  const res = await fetch("/api/session");

  const data = await res.json().catch(() => ({}));

  if (!res.ok) return;

  const box = document.getElementById("install");

  const w = document.getElementById("inst-win");

  const a = document.getElementById("inst-and");

  const note = document.getElementById("install-note");

  let any = false;

  const hostName = (data.install && data.install.androidVersionName) ||

    (data.host && data.host.versionName) || "";

  if (data.install && data.install.windows) {

    w.hidden = false;

    const winName = (data.install && data.install.windowsVersionName) || hostName;

    w.textContent = winName ? "Windows app v" + winName : "Windows app";

    w.setAttribute("download", "ComPhone.exe");

    any = true;

  }

  if (data.install && data.install.android) {

    a.hidden = false;

    a.textContent = hostName ? "Android app v" + hostName : "Android APK";

    a.setAttribute("download", "ComPhone.apk");

    any = true;

    if (note) {

      note.textContent =

        "Same signed build installs as an update over your existing ComPhone — enable “Install unknown apps” only for your browser or Files app, not global security off.";

      note.hidden = false;

    }

  }

  box.hidden = !any;

}



joinBtn.addEventListener("click", join);

codeInput.addEventListener("keydown", (e) => {

  if (e.key === "Enter") join();

});

zipBtn.addEventListener("click", downloadZip);



const preset = codeFromLocation();
if (preset) {
  codeInput.value = preset;
}


