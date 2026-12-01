const fs = require("fs");
const path = require("path");
const src = __dirname;
const dist = path.join(__dirname, "dist");
fs.mkdirSync(dist, { recursive: true });
for (const f of ["index.html", "style.css", "app.js"]) {
  fs.copyFileSync(path.join(src, f), path.join(dist, f));
}
console.log("frontend dist ready");
