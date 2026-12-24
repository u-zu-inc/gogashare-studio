// HTML Game Launcher - Electron main process
// ローカルHTTPサーバー経由でゲームを配信する。
// file:// では動かない fetch / ES Modules / Godot・Unity WebGL の
// SharedArrayBuffer (COOP/COEP) にも対応するため。
const { app, BrowserWindow, Menu, dialog, shell } = require('electron');
const http = require('http');
const fs = require('fs');
const path = require('path');

// <i18n-generated>
const I18N = {
 "ja": {
  "electronLoadTitle": "読み込みエラー",
  "electronLoadBody": "%s (%s)\n%s\ngame/index.html があるか確認してください。"
 },
 "en": {
  "electronLoadTitle": "Load error",
  "electronLoadBody": "%s (%s)\n%s\nCheck that game/index.html exists."
 },
 "zh-Hans": {
  "electronLoadTitle": "加载错误",
  "electronLoadBody": "%s (%s)\n%s\n请确认 game/index.html 是否存在。"
 },
 "zh-Hant": {
  "electronLoadTitle": "載入錯誤",
  "electronLoadBody": "%s (%s)\n%s\n請確認 game/index.html 是否存在。"
 },
 "ko": {
  "electronLoadTitle": "불러오기 오류",
  "electronLoadBody": "%s (%s)\n%s\ngame/index.html이 있는지 확인하세요."
 },
 "es": {
  "electronLoadTitle": "Error de carga",
  "electronLoadBody": "%s (%s)\n%s\nComprueba que existe game/index.html."
 },
 "pt": {
  "electronLoadTitle": "Erro ao carregar",
  "electronLoadBody": "%s (%s)\n%s\nVerifique se game/index.html existe."
 },
 "fr": {
  "electronLoadTitle": "Erreur de chargement",
  "electronLoadBody": "%s (%s)\n%s\nVérifiez que game/index.html existe."
 },
 "de": {
  "electronLoadTitle": "Ladefehler",
  "electronLoadBody": "%s (%s)\n%s\nPrüfe, ob game/index.html vorhanden ist."
 },
 "ru": {
  "electronLoadTitle": "Ошибка загрузки",
  "electronLoadBody": "%s (%s)\n%s\nПроверьте, что существует game/index.html."
 },
 "id": {
  "electronLoadTitle": "Kesalahan memuat",
  "electronLoadBody": "%s (%s)\n%s\nPeriksa apakah game/index.html ada."
 },
 "vi": {
  "electronLoadTitle": "Lỗi tải",
  "electronLoadBody": "%s (%s)\n%s\nHãy kiểm tra xem game/index.html có tồn tại không."
 },
 "th": {
  "electronLoadTitle": "ข้อผิดพลาดในการโหลด",
  "electronLoadBody": "%s (%s)\n%s\nตรวจสอบว่ามี game/index.html หรือไม่"
 },
 "tr": {
  "electronLoadTitle": "Yükleme hatası",
  "electronLoadBody": "%s (%s)\n%s\ngame/index.html dosyasının var olduğunu kontrol edin."
 },
 "ar": {
  "electronLoadTitle": "خطأ في التحميل",
  "electronLoadBody": "%s (%s)\n%s\nتحقق من وجود game/index.html."
 },
 "hi": {
  "electronLoadTitle": "लोड त्रुटि",
  "electronLoadBody": "%s (%s)\n%s\nजाँचें कि game/index.html मौजूद है।"
 },
 "af": {
  "electronLoadTitle": "Laaifout",
  "electronLoadBody": "%s (%s)\n%s\nKyk of game/index.html bestaan."
 },
 "sq": {
  "electronLoadTitle": "Gabim ngarkimi",
  "electronLoadBody": "%s (%s)\n%s\nKontrollo që ekziston game/index.html."
 },
 "am": {
  "electronLoadTitle": "የመጫን ስህተት",
  "electronLoadBody": "%s (%s)\n%s\ngame/index.html መኖሩን ያረጋግጡ።"
 },
 "hy": {
  "electronLoadTitle": "Բեռնման սխալ",
  "electronLoadBody": "%s (%s)\n%s\nՍտուգեք, որ game/index.html ֆայլը գոյություն ունի։"
 },
 "az": {
  "electronLoadTitle": "Yükləmə xətası",
  "electronLoadBody": "%s (%s)\n%s\ngame/index.html faylının olduğunu yoxlayın."
 },
 "eu": {
  "electronLoadTitle": "Kargatze-errorea",
  "electronLoadBody": "%s (%s)\n%s\nEgiaztatu game/index.html badagoela."
 },
 "be": {
  "electronLoadTitle": "Памылка загрузкі",
  "electronLoadBody": "%s (%s)\n%s\nПраверце, ці існуе game/index.html."
 },
 "bn": {
  "electronLoadTitle": "লোড করতে ত্রুটি",
  "electronLoadBody": "%s (%s)\n%s\ngame/index.html আছে কি না দেখুন।"
 },
 "bg": {
  "electronLoadTitle": "Грешка при зареждане",
  "electronLoadBody": "%s (%s)\n%s\nПроверете дали game/index.html съществува."
 },
 "my": {
  "electronLoadTitle": "ဖွင့်ရာတွင် အမှား",
  "electronLoadBody": "%s (%s)\n%s\ngame/index.html ရှိမရှိ စစ်ဆေးပါ။"
 },
 "ca": {
  "electronLoadTitle": "Error de càrrega",
  "electronLoadBody": "%s (%s)\n%s\nComprova que existeix game/index.html."
 },
 "hr": {
  "electronLoadTitle": "Pogreška učitavanja",
  "electronLoadBody": "%s (%s)\n%s\nProvjerite postoji li game/index.html."
 },
 "cs": {
  "electronLoadTitle": "Chyba načítání",
  "electronLoadBody": "%s (%s)\n%s\nZkontrolujte, zda existuje game/index.html."
 },
 "da": {
  "electronLoadTitle": "Indlæsningsfejl",
  "electronLoadBody": "%s (%s)\n%s\nKontrollér, at game/index.html findes."
 },
 "nl": {
  "electronLoadTitle": "Laadfout",
  "electronLoadBody": "%s (%s)\n%s\nControleer of game/index.html bestaat."
 },
 "et": {
  "electronLoadTitle": "Laadimisviga",
  "electronLoadBody": "%s (%s)\n%s\nKontrolli, kas game/index.html on olemas."
 },
 "fil": {
  "electronLoadTitle": "Error sa pag-load",
  "electronLoadBody": "%s (%s)\n%s\nTiyaking may game/index.html."
 },
 "fi": {
  "electronLoadTitle": "Latausvirhe",
  "electronLoadBody": "%s (%s)\n%s\nTarkista, että game/index.html on olemassa."
 },
 "gl": {
  "electronLoadTitle": "Erro de carga",
  "electronLoadBody": "%s (%s)\n%s\nComproba que existe game/index.html."
 },
 "ka": {
  "electronLoadTitle": "ჩატვირთვის შეცდომა",
  "electronLoadBody": "%s (%s)\n%s\nშეამოწმეთ, არსებობს თუ არა game/index.html."
 },
 "el": {
  "electronLoadTitle": "Σφάλμα φόρτωσης",
  "electronLoadBody": "%s (%s)\n%s\nΕλέγξτε ότι υπάρχει το game/index.html."
 },
 "gu": {
  "electronLoadTitle": "લોડ કરવામાં ભૂલ",
  "electronLoadBody": "%s (%s)\n%s\ngame/index.html છે કે નહીં તે તપાસો."
 },
 "he": {
  "electronLoadTitle": "שגיאת טעינה",
  "electronLoadBody": "%s (%s)\n%s\nבדקו שהקובץ game/index.html קיים."
 },
 "hu": {
  "electronLoadTitle": "Betöltési hiba",
  "electronLoadBody": "%s (%s)\n%s\nEllenőrizd, hogy létezik-e a game/index.html."
 },
 "is": {
  "electronLoadTitle": "Hleðsluvilla",
  "electronLoadBody": "%s (%s)\n%s\nAthugaðu hvort game/index.html sé til."
 },
 "it": {
  "electronLoadTitle": "Errore di caricamento",
  "electronLoadBody": "%s (%s)\n%s\nControlla che game/index.html esista."
 },
 "kn": {
  "electronLoadTitle": "ಲೋಡ್ ದೋಷ",
  "electronLoadBody": "%s (%s)\n%s\ngame/index.html ಇದೆಯೇ ಎಂದು ಪರಿಶೀಲಿಸಿ."
 },
 "kk": {
  "electronLoadTitle": "Жүктеу қатесі",
  "electronLoadBody": "%s (%s)\n%s\ngame/index.html бар екенін тексеріңіз."
 },
 "km": {
  "electronLoadTitle": "កំហុសក្នុងការផ្ទុក",
  "electronLoadBody": "%s (%s)\n%s\nសូមពិនិត្យថាមាន game/index.html។"
 },
 "lo": {
  "electronLoadTitle": "ຂໍ້ຜິດພາດໃນການໂຫຼດ",
  "electronLoadBody": "%s (%s)\n%s\nກວດເບິ່ງວ່າມີ game/index.html."
 },
 "lv": {
  "electronLoadTitle": "Ielādes kļūda",
  "electronLoadBody": "%s (%s)\n%s\nPārbaudiet, vai pastāv game/index.html."
 },
 "lt": {
  "electronLoadTitle": "Įkėlimo klaida",
  "electronLoadBody": "%s (%s)\n%s\nPatikrinkite, ar yra game/index.html."
 },
 "mk": {
  "electronLoadTitle": "Грешка при вчитување",
  "electronLoadBody": "%s (%s)\n%s\nПроверете дали постои game/index.html."
 },
 "ms": {
  "electronLoadTitle": "Ralat memuatkan",
  "electronLoadBody": "%s (%s)\n%s\nPeriksa sama ada game/index.html wujud."
 },
 "ml": {
  "electronLoadTitle": "ലോഡ് ചെയ്യുന്നതിൽ പിശക്",
  "electronLoadBody": "%s (%s)\n%s\ngame/index.html ഉണ്ടോ എന്ന് നോക്കൂ."
 },
 "mr": {
  "electronLoadTitle": "लोड करताना त्रुटी",
  "electronLoadBody": "%s (%s)\n%s\ngame/index.html आहे का ते तपासा."
 },
 "mn": {
  "electronLoadTitle": "Ачаалах алдаа",
  "electronLoadBody": "%s (%s)\n%s\ngame/index.html байгаа эсэхийг шалгана уу."
 },
 "ne": {
  "electronLoadTitle": "लोड गर्दा त्रुटि",
  "electronLoadBody": "%s (%s)\n%s\ngame/index.html छ कि छैन हेर्नुहोस्।"
 },
 "nb": {
  "electronLoadTitle": "Innlastingsfeil",
  "electronLoadBody": "%s (%s)\n%s\nKontroller at game/index.html finnes."
 },
 "fa": {
  "electronLoadTitle": "خطای بارگیری",
  "electronLoadBody": "%s (%s)\n%s\nبررسی کنید که game/index.html وجود داشته باشد."
 },
 "pl": {
  "electronLoadTitle": "Błąd wczytywania",
  "electronLoadBody": "%s (%s)\n%s\nSprawdź, czy istnieje game/index.html."
 },
 "pa": {
  "electronLoadTitle": "ਲੋਡ ਕਰਨ ਵਿੱਚ ਗਲਤੀ",
  "electronLoadBody": "%s (%s)\n%s\nਵੇਖੋ ਕਿ game/index.html ਮੌਜੂਦ ਹੈ।"
 },
 "ro": {
  "electronLoadTitle": "Eroare de încărcare",
  "electronLoadBody": "%s (%s)\n%s\nVerifică dacă există game/index.html."
 },
 "sr": {
  "electronLoadTitle": "Грешка при учитавању",
  "electronLoadBody": "%s (%s)\n%s\nПроверите да ли постоји game/index.html."
 },
 "si": {
  "electronLoadTitle": "පූරණ දෝෂය",
  "electronLoadBody": "%s (%s)\n%s\ngame/index.html තිබේදැයි බලන්න."
 },
 "sk": {
  "electronLoadTitle": "Chyba načítania",
  "electronLoadBody": "%s (%s)\n%s\nSkontrolujte, či existuje game/index.html."
 },
 "sl": {
  "electronLoadTitle": "Napaka pri nalaganju",
  "electronLoadBody": "%s (%s)\n%s\nPreverite, ali obstaja game/index.html."
 },
 "sw": {
  "electronLoadTitle": "Hitilafu ya kupakia",
  "electronLoadBody": "%s (%s)\n%s\nHakikisha game/index.html ipo."
 },
 "sv": {
  "electronLoadTitle": "Laddningsfel",
  "electronLoadBody": "%s (%s)\n%s\nKontrollera att game/index.html finns."
 },
 "ta": {
  "electronLoadTitle": "ஏற்றுவதில் பிழை",
  "electronLoadBody": "%s (%s)\n%s\ngame/index.html உள்ளதா எனப் பார்க்கவும்."
 },
 "te": {
  "electronLoadTitle": "లోడ్ లోపం",
  "electronLoadBody": "%s (%s)\n%s\ngame/index.html ఉందో లేదో చూడండి."
 },
 "uk": {
  "electronLoadTitle": "Помилка завантаження",
  "electronLoadBody": "%s (%s)\n%s\nПеревірте, чи існує game/index.html."
 },
 "ur": {
  "electronLoadTitle": "لوڈ کرنے میں خرابی",
  "electronLoadBody": "%s (%s)\n%s\nدیکھیں کہ game/index.html موجود ہے۔"
 },
 "uz": {
  "electronLoadTitle": "Yuklash xatosi",
  "electronLoadBody": "%s (%s)\n%s\ngame/index.html mavjudligini tekshiring."
 }
};
// </i18n-generated>
function playerLang() {
  // The Windows display language; getLocale() only knows Chromium's own languages.
  const loc = String((app.getPreferredSystemLanguages && app.getPreferredSystemLanguages()[0]) || app.getLocale() || 'en').toLowerCase().replace(/_/g, '-');
  let primary = loc.split('-')[0];
  if (primary === 'zh') return /hant|-(tw|hk|mo)/.test(loc) ? 'zh-Hant' : 'zh-Hans';
  if (primary === 'pa' && loc.includes('arab')) primary = 'ur';
  primary = { no: 'nb', nn: 'nb', tl: 'fil', iw: 'he', in: 'id', prs: 'fa' }[primary] || primary;
  return I18N[primary] ? primary : 'en';
}
function playerT(key, ...args) {
  let s = (I18N[playerLang()] || I18N.en || {})[key] || key;
  for (const a of args) s = s.replace('%s', String(a));
  return s;
}

let config = { title: 'HTML Game', width: 1280, height: 720, fullscreen: false, resizable: true, kiosk: false, entry: 'index.html', displayMode: 'auto', windowMode: 'window' };
try { config = { ...config, ...JSON.parse(fs.readFileSync(path.join(__dirname, 'config.json'), 'utf8')) }; } catch {}

// Save data must survive restarts and be findable for Steam Cloud
// Auto-Cloud. Two things are pinned down here:
//  1. userData: %LOCALAPPDATA%\Html2ExeGames\<title> (same place as
//     the Lite player), instead of Electron's default %APPDATA% folder.
//  2. The local server port: localStorage/IndexedDB are keyed by
//     origin (http://127.0.0.1:<port>), so a random port each launch
//     would orphan the saves. The port is derived from the title and
//     is therefore the same on every launch (see startServer).
const safeTitle = String(config.title || 'HTML Game').replace(/[\\/:*?"<>|]/g, '_');
try {
  const base = process.env.LOCALAPPDATA || app.getPath('appData');
  app.setPath('userData', path.join(base, 'Html2ExeGames', safeTitle));
} catch {}
function stablePort() {
  let h = 0;
  for (const ch of safeTitle) h = ((h * 31) + ch.codePointAt(0)) >>> 0;
  return 21000 + (h % 18000);
}
// Started twice: show the window that is already open. A second copy would
// need another port and would look as if the save were gone.
if (!app.requestSingleInstanceLock()) app.exit(0);
app.on('second-instance', () => {
  const w = BrowserWindow.getAllWindows()[0];
  if (w) { if (w.isMinimized()) w.restore(); w.focus(); }
});

const MIME = { '.html':'text/html; charset=utf-8','.htm':'text/html; charset=utf-8','.js':'text/javascript','.mjs':'text/javascript','.json':'application/json','.css':'text/css','.png':'image/png','.jpg':'image/jpeg','.jpeg':'image/jpeg','.gif':'image/gif','.webp':'image/webp','.svg':'image/svg+xml','.ico':'image/x-icon','.mp3':'audio/mpeg','.ogg':'audio/ogg','.wav':'audio/wav','.mp4':'video/mp4','.webm':'video/webm','.wasm':'application/wasm','.data':'application/octet-stream','.mem':'application/octet-stream','.bin':'application/octet-stream','.ttf':'font/ttf','.otf':'font/otf','.woff':'font/woff','.woff2':'font/woff2','.txt':'text/plain; charset=utf-8','.xml':'text/xml','.csv':'text/csv' };
const root = path.join(__dirname, 'game');

function startServer() {
  return new Promise(resolve => {
    const server = http.createServer((req, res) => {
      try {
        let urlPath = decodeURIComponent(new URL(req.url, 'http://localhost').pathname);
        if (urlPath === '/') {
          const mode = ['scroll','fit'].includes(config.displayMode) ? config.displayMode : 'auto';
          const js = `
const MODE = "__MODE__";
const f = document.getElementById('f');
let manual = 1;
function measure(){ try{ const d=f.contentDocument; if(!d) return null; const e=d.scrollingElement||d.documentElement; return { w: Math.max(e.scrollWidth, d.body?d.body.scrollWidth:0), h: Math.max(e.scrollHeight, d.body?d.body.scrollHeight:0) }; }catch(err){ return null; } }
function apply(){ const m = measure(); if(!m) return; const vw = innerWidth, vh = innerHeight;
  if(MODE === 'scroll'){ f.style.transform=''; f.style.width='100%'; f.style.height = Math.max(m.h, vh) + 'px'; document.body.style.overflow='auto'; document.body.style.height='auto'; document.documentElement.style.height='auto'; return; }
  const overflow = m.w > vw + 4 || m.h > vh + 4;
  if(MODE === 'auto' && !overflow && manual === 1){ f.style.transform=''; f.style.width='100%'; f.style.height='100%'; document.body.style.overflow='hidden'; return; }
  let s = Math.min(1, vw / Math.max(m.w,1), vh / Math.max(m.h,1)) * manual;
  f.style.width = m.w + 'px'; f.style.height = m.h + 'px';
  f.style.transform = 'scale(' + s + ')'; f.style.transformOrigin = 'top center';
  document.body.style.height = (m.h * s) + 'px'; document.body.style.overflow = 'hidden';
}
f.addEventListener('load', () => { try{ f.contentWindow.focus(); }catch(e){} apply(); setTimeout(apply, 300); setTimeout(apply, 1200); });
addEventListener('resize', apply);
addEventListener('keydown', e => { if(e.ctrlKey && (e.key==='+'||e.key==='=')){ manual *= 1.1; apply(); } if(e.ctrlKey && e.key==='-'){ manual /= 1.1; apply(); } if(e.ctrlKey && e.key==='0'){ manual = 1; apply(); } });
setInterval(apply, 2000);
`.replace('__MODE__', mode);
          res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8', 'Cross-Origin-Opener-Policy': 'same-origin', 'Cross-Origin-Embedder-Policy': 'require-corp' });
          return res.end('<!doctype html><html><head><meta charset="utf-8"><title>' + config.title + '</title><style>html,body{margin:0;padding:0;background:#000;height:100%}iframe{border:0;display:block;margin:0 auto;width:100%;height:100%}</style></head><body><iframe id="f" src="/' + (config.entry || 'index.html') + '?raw=1" allow="autoplay; fullscreen; gamepad"></iframe><script>' + js + '</' + 'script></body></html>');
        }
        const file = path.normalize(path.join(root, urlPath));
        if (!file.startsWith(root + path.sep)) { res.writeHead(403); return res.end('Forbidden'); }
        if (!fs.existsSync(file) || fs.statSync(file).isDirectory()) { res.writeHead(404); return res.end('Not Found: ' + urlPath); }
        res.writeHead(200, {
          'Content-Type': MIME[path.extname(file).toLowerCase()] || 'application/octet-stream',
          'Cross-Origin-Opener-Policy': 'same-origin',
          'Cross-Origin-Embedder-Policy': 'require-corp',
          'Cross-Origin-Resource-Policy': 'same-origin',
          'Cache-Control': 'no-cache'
        });
        fs.createReadStream(file).pipe(res);
      } catch (e) { res.writeHead(500); res.end(String(e)); }
    });
    // Stable port first (keeps the localStorage origin identical
    // across launches). It can be busy for a moment when the game is
    // reopened right after closing: wait up to 5 seconds, and only
    // then fall back to nearby ports.
    const first = stablePort();
    let attempt = 0, waits = 0;
    const tryListen = () => {
      server.once('error', () => { if (attempt === 0 && ++waits <= 25) setTimeout(tryListen, 200); else if (++attempt < 20) tryListen(); else server.listen(0, '127.0.0.1', () => resolve(server.address().port)); });
      server.listen(first + attempt, '127.0.0.1', () => resolve(server.address().port));
    };
    tryListen();
  });
}

app.whenReady().then(async () => {
  Menu.setApplicationMenu(null);
  const port = await startServer();
  const win = new BrowserWindow({
    title: config.title, width: config.width, height: config.height,
    fullscreen: !!config.fullscreen || config.windowMode === 'fullscreen', kiosk: !!config.kiosk, resizable: config.resizable !== false,
    autoHideMenuBar: true, backgroundColor: '#000000',
    icon: fs.existsSync(path.join(__dirname, 'icon.ico')) ? path.join(__dirname, 'icon.ico') : undefined,
    webPreferences: { contextIsolation: true, nodeIntegration: false }
  });
  if (config.windowMode === 'maximized') win.maximize();
  // F11=フルスクリーン切替, Esc=フルスクリーン解除, F12=DevTools(開発時のみ手動)
  win.webContents.on('before-input-event', (e, input) => {
    if (input.key === 'F11') win.setFullScreen(!win.isFullScreen());
    if (input.key === 'Escape' && win.isFullScreen()) win.setFullScreen(false);
  });
  win.webContents.on('did-fail-load', (_e, code, desc, url) => {
    dialog.showErrorBox(playerT('electronLoadTitle'), playerT('electronLoadBody', desc, code, url));
  });
  // Links to websites open in the player's browser, never inside the game.
  const home = `http://127.0.0.1:${port}/`;
  const outside = url => { if (/^https?:\/\//i.test(url)) shell.openExternal(url); };
  win.webContents.setWindowOpenHandler(({ url }) => {
    if (url.startsWith(home) || url === 'about:blank') return { action: 'allow' };
    outside(url); return { action: 'deny' };
  });
  win.webContents.on('will-navigate', (e, url) => { if (!url.startsWith(home)) { e.preventDefault(); outside(url); } });
  win.loadURL(home);
});
app.on('window-all-closed', () => app.quit());
