import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import subsetFont from 'subset-font';
import { buildGuide } from './build_guide.mjs';

const scriptDir = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(scriptDir, '..', '..');
const fontsDir = path.join(scriptDir, 'fonts');
const manifestPath = path.join(fontsDir, 'manifest.json');

function parseArgs(argv) {
  const opts = { src: '', commit: '' };
  for (let i = 2; i < argv.length; i += 1) {
    const arg = argv[i];
    if (arg === '--src') opts.src = argv[++i] ?? '';
    else if (arg === '--commit') opts.commit = argv[++i] ?? '';
    else throw new Error(`未知参数: ${arg}`);
  }
  return opts;
}

async function download(url, dest) {
  const res = await fetch(url);
  if (!res.ok) throw new Error(`下载失败 ${res.status}: ${url}`);
  fs.writeFileSync(dest, Buffer.from(await res.arrayBuffer()));
}

async function main() {
  const opts = parseArgs(process.argv);
  const prev = fs.existsSync(manifestPath)
    ? JSON.parse(fs.readFileSync(manifestPath, 'utf8'))
    : {
        upstream: 'https://github.com/notofonts/noto-cjk',
        commit: 'f8d157532fbfaeda587e826d4cd5b21a49186f7c',
      };
  const commit = opts.commit || prev.commit;
  const baseUrl = `https://raw.githubusercontent.com/notofonts/noto-cjk/${commit}`;
  const srcDir = opts.src
    ? path.resolve(opts.src)
    : path.join(repoRoot, 'tmp', 'fonts-src', commit);
  fs.mkdirSync(srcDir, { recursive: true });

  const sources = [
    ['Sans/OTF/SimplifiedChinese/NotoSansCJKsc-Regular.otf', 'NotoSansCJKsc-Regular.otf'],
    ['Sans/OTF/SimplifiedChinese/NotoSansCJKsc-Bold.otf', 'NotoSansCJKsc-Bold.otf'],
    ['Sans/LICENSE', 'LICENSE'],
  ];
  for (const [remote, local] of sources) {
    const dest = path.join(srcDir, local);
    if (!opts.src || !fs.existsSync(dest)) {
      console.log(`下载 ${baseUrl}/${remote}`);
      await download(`${baseUrl}/${remote}`, dest);
    }
  }

  const pkg = JSON.parse(fs.readFileSync(path.join(repoRoot, 'src/frontend/package.json'), 'utf8'));
  const { plainText } = buildGuide(pkg.version);
  const allChars = new Set(`${plainText}${Array.from({ length: 95 }, (_, i) => String.fromCharCode(32 + i)).join('')}`);
  const chars = [...allChars].sort((a, b) => a.codePointAt(0) - b.codePointAt(0)).join('');
  const subsetText = chars;

  fs.mkdirSync(fontsDir, { recursive: true });
  const outputs = [
    ['NotoSansCJKsc-Regular.otf', 'NotoSansSC-Regular.woff2'],
    ['NotoSansCJKsc-Bold.otf', 'NotoSansSC-Bold.woff2'],
  ];
  const files = {};
  for (const [input, output] of outputs) {
    const woff2 = await subsetFont(fs.readFileSync(path.join(srcDir, input)), subsetText, { targetFormat: 'woff2' });
    fs.writeFileSync(path.join(fontsDir, output), woff2);
    files[output] = { bytes: woff2.byteLength };
    console.log(`生成 ${output}: ${(woff2.byteLength / 1024).toFixed(1)} KiB`);
  }

  fs.writeFileSync(path.join(fontsDir, 'charset.json'), `${JSON.stringify({ count: allChars.size, chars }, null, 2)}\n`);
  fs.copyFileSync(path.join(srcDir, 'LICENSE'), path.join(fontsDir, 'OFL.txt'));
  const manifest = {
    family: 'Noto Sans CJK SC',
    upstream: prev.upstream,
    commit,
    license: 'SIL OFL 1.1（见 OFL.txt）',
    glyphCount: allChars.size,
    files,
  };
  fs.writeFileSync(manifestPath, `${JSON.stringify(manifest, null, 2)}\n`);
  console.log(`字体子集已更新（${allChars.size} 字符）→ ${fontsDir}`);
}

main().catch((err) => {
  console.error(err.message ?? err);
  process.exit(1);
});
