// Pilote la fenêtre Faisceau (WebView2) par son port de débogage et vérifie ce que la page voit.
import { writeFileSync } from 'node:fs';
const wait = ms => new Promise(r => setTimeout(r, ms));
let page;
for (let i = 0; i < 60 && !page; i++) {
  try { page = (await (await fetch('http://127.0.0.1:9333/json')).json()).find(p => p.type === 'page' && p.url.startsWith('http://127.0.0.1:47815')); } catch {}
  if (!page) await wait(500);
}
if (!page) throw new Error('fenêtre introuvable');
const ws = new WebSocket(page.webSocketDebuggerUrl); await new Promise((s, e) => { ws.onopen = s; ws.onerror = e; });
let n = 0; const wait4 = new Map(); ws.onmessage = m => { const d = JSON.parse(m.data); wait4.get(d.id)?.(d); };
const cmd = (method, params = {}) => new Promise(r => { const id = ++n; wait4.set(id, r); ws.send(JSON.stringify({ id, method, params })); });
const ev = async expression => { const r = await cmd('Runtime.evaluate', { expression, awaitPromise: true, returnByValue: true }); if (r.result.exceptionDetails) throw new Error(JSON.stringify(r.result.exceptionDetails)); return r.result.result.value; };
for (let i = 0; i < 40 && !(await ev('!!document.querySelector(".sp-v")')); i++) await wait(300);
const out = {
  version: await ev('document.querySelector(".sp-v").textContent'),
  transfert: await ev('localStorage.getItem("faisceau.essai")'),
  motifs: await ev('new Promise((s,e)=>{const r=indexedDB.open("faisceau",1);r.onsuccess=()=>{const q=r.result.transaction("kv").objectStore("kv").get("bedref");q.onsuccess=()=>s(q.result||null);q.onerror=()=>s("erreur")};r.onerror=()=>s("erreur")})'),
  ping: await ev('fetch("/api/ping",{method:"POST",headers:{"X-Faisceau":"1"},body:"{}"}).then(r=>r.json())'),
  ports: await ev('fetch("/api/serial/list",{method:"POST",headers:{"X-Faisceau":"1"},body:"{}"}).then(r=>r.json())'),
};
await wait(7000);
out.accueil = await ev('!document.querySelector("#modal").hidden && document.querySelector("#dlg h2").textContent');
const shot = await cmd('Page.captureScreenshot', { format: 'png' }); writeFileSync('fenetre-page.png', Buffer.from(shot.result.data, 'base64'));
if (process.argv[2] === 'travail') await ev('fetch("/api/busy",{method:"POST",headers:{"X-Faisceau":"1"},body:"{\\"on\\":true}"}).then(r=>r.ok)');
console.log(JSON.stringify(out, null, 1));
if (!out.ping.native || out.transfert !== 'ok' || out.motifs !== 'photo' || out.ports.err || !out.accueil) throw new Error('la fenêtre Faisceau ne se comporte pas comme prévu');
ws.close(); process.exit(0);
