import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { Marked } from 'marked';
import subsetFont from 'subset-font';

const scriptDir = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(scriptDir, '..', '..');

export const CHAPTERS = [
  { id: 'c1', file: 'doc/usage/quickstart.md', kicker: '第一部分', short: '快速开始' },
  { id: 'c2', file: 'doc/usage/scenarios.md', kicker: '第二部分', short: '场景配置与验证配方' },
  { id: 'c3', file: 'doc/usage/automation.md', kicker: '第三部分', short: '自动化接入与 Docker 部署' },
  { id: 'c4', file: 'DISCLAIMER.md', kicker: '附录', short: '法律免责声明' },
];

const DOC_TARGETS = new Map([
  ['quickstart.md', 'c1'],
  ['scenarios.md', 'c2'],
  ['automation.md', 'c3'],
  ['DISCLAIMER.md', 'c4'],
]);

function parseArgs(argv) {
  const opts = { version: '', out: path.join(repoRoot, 'tmp', 'guide') };
  for (let i = 2; i < argv.length; i += 1) {
    const arg = argv[i];
    if (arg === '--version') opts.version = argv[++i] ?? '';
    else if (arg === '--out') opts.out = argv[++i] ?? '';
    else throw new Error(`未知参数: ${arg}`);
  }
  if (!opts.version) {
    const pkg = JSON.parse(fs.readFileSync(path.join(repoRoot, 'src/frontend/package.json'), 'utf8'));
    opts.version = pkg.version;
  }
  if (!opts.version) throw new Error('未能确定教程版本号');
  return opts;
}

function githubSlug(text) {
  return text
    .replace(/!\[([^\]]*)\]\([^)]*\)/g, '$1')
    .replace(/\[([^\]]+)\]\([^)]*\)/g, '$1')
    .replace(/[`*_~]/g, '')
    .trim()
    .toLowerCase()
    .replace(/[^\p{L}\p{N}\s_-]/gu, '')
    .replace(/\s+/g, '-');
}

function rewriteLinks(markdown, sourceFile, tag) {
  const sourceDir = path.posix.dirname(sourceFile);
  return markdown.replace(/\[([^\]]+)\]\(([^)\s]+)([^)]*)\)/g, (full, text, target, suffix) => {
    if (/^(https?:|mailto:|#)/.test(target)) return full;
    const [rawFile, anchor] = target.split('#');
    const chapterId = DOC_TARGETS.get(rawFile);
    if (chapterId) {
      const slug = anchor ? `${chapterId}-${anchor.toLowerCase()}` : chapterId;
      const label = text === rawFile ? CHAPTERS.find((c) => c.id === chapterId).short : text;
      return `[${label}](#${slug}${suffix})`;
    }
    const repoPath = path.posix.normalize(path.posix.join(sourceDir, rawFile));
    const url = `https://github.com/GitHubNull/dingdong-pipeline-range/blob/${tag}/${repoPath}${anchor ? `#${anchor}` : ''}`;
    return `[${text}](${url}${suffix})`;
  });
}

function scanHeadings(markdown, chapterId) {
  const headings = [];
  const used = new Map();
  let inFence = false;
  for (const line of markdown.split('\n')) {
    if (/^\s*(```|~~~)/.test(line)) {
      inFence = !inFence;
      continue;
    }
    if (inFence) continue;
    const m = line.match(/^(#{1,6})\s+(.+?)\s*#*\s*$/);
    if (!m) continue;
    const depth = m[1].length;
    const base = depth === 1 ? chapterId : `${chapterId}-${githubSlug(m[2])}`;
    const count = used.get(base) ?? 0;
    used.set(base, count + 1);
    const id = count === 0 ? base : `${base}-${count}`;
    headings.push({ depth, text: m[2], id });
  }
  return headings;
}

function renderChapter(chapter, markdown) {
  const headings = scanHeadings(markdown, chapter.id);
  let cursor = 0;
  const md = new Marked({
    gfm: true,
    renderer: {
      heading({ tokens, depth }) {
        const inline = this.parser.parseInline(tokens);
        const heading = headings[cursor++];
        if (!heading) throw new Error(`标题计数不一致: ${chapter.file}`);
        return `<h${depth} id="${heading.id}">${inline}</h${depth}>\n`;
      },
    },
  });
  const body = md
    .parse(markdown)
    .replace(/<table>([\s\S]*?)<\/table>/g, '<div class="table-wrap"><table>$1</table></div>');
  if (cursor !== headings.length) throw new Error(`标题渲染数不一致: ${chapter.file}`);
  return { headings, body };
}

function escapeHtml(text) {
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}

function decodeEntities(text) {
  const named = { amp: '&', lt: '<', gt: '>', quot: '"', apos: "'", nbsp: ' ' };
  return text.replace(/&(#x[0-9a-fA-F]+|#\d+|[a-zA-Z]+);/g, (full, entity) => {
    if (entity.startsWith('#x')) return String.fromCodePoint(parseInt(entity.slice(2), 16));
    if (entity.startsWith('#')) return String.fromCodePoint(parseInt(entity.slice(1), 10));
    return named[entity] ?? full;
  });
}

export function extractPlainText(html) {
  const visible = html
    .replace(/<style\b[\s\S]*?<\/style>/gi, '')
    .replace(/<script\b[\s\S]*?<\/script>/gi, '')
    .replace(/<svg\b[\s\S]*?<\/svg>/gi, '')
    .replace(/<!--[\s\S]*?-->/g, '')
    .replace(/<[^>]+>/g, '');
  return decodeEntities(visible);
}

export function buildGuide(versionInput) {
  const tag = versionInput.startsWith('v') ? versionInput : `v${versionInput}`;
  const version = tag.replace(/^v/, '');
  const css = fs.readFileSync(path.join(scriptDir, 'guide.css'), 'utf8');
  const logoSvg = fs.readFileSync(path.join(repoRoot, 'doc/assets/logo.svg'), 'utf8')
    .replace(/<\?xml[^>]*>\s*/g, '')
    .replace(/<!DOCTYPE[^>]*>\s*/g, '')
    .trim();
  const now = new Date();
  const date = `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}-${String(now.getDate()).padStart(2, '0')}`;

  const chapters = CHAPTERS.map((chapter) => {
    const raw = fs.readFileSync(path.join(repoRoot, chapter.file), 'utf8');
    const linked = rewriteLinks(raw, chapter.file, tag);
    const { headings, body } = renderChapter(chapter, linked);
    const title = headings.find((h) => h.depth === 1);
    if (!title) throw new Error(`${chapter.file} 缺少一级标题`);
    return { chapter, linked: linked.trim(), headings, body, title };
  });

  const mdToc = chapters
    .map(({ chapter, title, headings }) => {
      const subs = headings
        .filter((h) => h.depth === 2)
        .map((h) => `  - [${h.text}](#${h.id})`);
      return [`- [${title.text}](#${chapter.id})`, ...subs].join('\n');
    })
    .join('\n');

  const combinedMarkdown = [
    `# 叮咚流水线靶场使用教程（${tag}）`,
    '',
    `> 生成日期：${date} · 涵盖快速开始、S1–S14 配置配方、CLI/MCP 自动化、Docker 部署与法律免责声明。`,
    '> 仅限本机授权测试与合法用途，所有内置密钥均为公开测试常量。',
    '',
    '## 目录',
    '',
    mdToc,
    ...chapters.map(({ chapter, linked }) => [
      '',
      '---',
      '',
      `<!-- ${chapter.kicker} · ${chapter.file} -->`,
      '',
      linked.replace(/^#\s+(.+)$/m, `<a id="${chapter.id}"></a>\n\n# $1`),
    ].join('\n')),
    '',
  ].join('\n').replace(/\n{3,}/g, '\n\n');

  const baseName = `dingdong-pipeline-range-guide-${version}`;
  const chaptersHtml = chapters
    .map(({ chapter, body }) => `
<section class="chapter">
  <div class="chapter-kicker">${escapeHtml(chapter.kicker)}</div>
  ${body}
</section>`)
    .join('\n');

  const tocHtml = chapters
    .map(({ chapter, title, headings }) => {
      const subs = headings
        .filter((h) => h.depth === 2)
        .map((h) => `<li class="toc-h2"><a href="#${h.id}">${escapeHtml(h.text)}</a></li>`)
        .join('');
      return `<li><a href="#${chapter.id}">${escapeHtml(title.text)}</a><ul>${subs}</ul></li>`;
    })
    .join('');

  const html = `<!doctype html>
<html lang="zh-CN">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>叮咚流水线靶场使用教程（${escapeHtml(tag)}）</title>
  <style>
/*__EMBEDDED_FONTS__*/
${css}
  </style>
</head>
<body>
  <header class="cover">
    <div class="logo">${logoSvg}</div>
    <span class="badge">DINGDONG PIPELINE RANGE · 使用教程</span>
    <h1>叮咚流水线靶场使用教程</h1>
    <p class="subtitle">面向叮咚 HTTP 代理「流水线」的确定性报文安全靶场：展示副本解密可改，线上副本密文直通</p>
    <div class="meta">
      版本：<strong>${escapeHtml(tag)}</strong><br>
      生成日期：${date}<br>
      内容来源：<code>doc/usage/</code> 与 <code>DISCLAIMER.md</code>
    </div>
    <p class="notice"><strong>合规提示：</strong>本靶场仅限用于本机授权测试与合法用途，默认仅监听 127.0.0.1，所有密钥均为公开测试常量。下载、构建或使用本项目即表示同意附录《法律免责声明》。</p>
  </header>

  <nav class="toc">
    <p class="toc-title">目录</p>
    <ul>
      ${tocHtml}
    </ul>
  </nav>

  <main>
    ${chaptersHtml}
  </main>
</body>
</html>
`;

  return { version, tag, date, baseName, combinedMarkdown, html, plainText: extractPlainText(html) };
}

async function embedFonts(html, plainText) {
  const fontsDir = path.join(scriptDir, 'fonts');
  const { chars } = JSON.parse(fs.readFileSync(path.join(fontsDir, 'charset.json'), 'utf8'));
  const covered = new Set(chars);
  const subsetText = `${plainText}${Array.from({ length: 95 }, (_, i) => String.fromCharCode(32 + i)).join('')}`;
  const missing = [...new Set(subsetText)].filter((ch) => !covered.has(ch));
  if (missing.length > 0) {
    throw new Error(
      `教程包含字体子集未覆盖的字符（${missing.length} 个）: ${missing.slice(0, 20).join(' ')}\n`
      + '请先运行 node scripts/docs/update-font.mjs 重新生成内嵌字体子集',
    );
  }

  const faces = [];
  for (const [weight, file] of [[400, 'NotoSansSC-Regular.woff2'], [700, 'NotoSansSC-Bold.woff2']]) {
    const woff2 = await subsetFont(fs.readFileSync(path.join(fontsDir, file)), subsetText, { targetFormat: 'woff2' });
    faces.push(
      `@font-face {\n`
      + `  font-family: "Guide Sans";\n`
      + `  font-style: normal;\n`
      + `  font-weight: ${weight};\n`
      + `  font-display: block;\n`
      + `  src: url(data:font/woff2;base64,${Buffer.from(woff2).toString('base64')}) format("woff2");\n`
      + `}`,
    );
  }
  return html.replace('/*__EMBEDDED_FONTS__*/', faces.join('\n'));
}

async function main() {
  const opts = parseArgs(process.argv);
  const guide = buildGuide(opts.version);
  const html = await embedFonts(guide.html, guide.plainText);

  const externalRefs = html.match(/<(?:img|script|link|iframe|source|video|audio)\b[^>]*\b(?:src|href|srcset)\s*=\s*["']https?:\/\/[^"']*["']|url\(\s*["']?https?:\/\/|@import\s+["']https?:\/\//gi) ?? [];
  if (externalRefs.length > 0) {
    throw new Error(`HTML 含外部资源加载，违反离线自包含约束: ${externalRefs.join(', ')}`);
  }

  fs.mkdirSync(opts.out, { recursive: true });
  fs.writeFileSync(path.join(opts.out, `${guide.baseName}.md`), guide.combinedMarkdown);
  fs.writeFileSync(path.join(opts.out, `${guide.baseName}.html`), html);
  fs.writeFileSync(
    path.join(opts.out, 'manifest.json'),
    `${JSON.stringify({ version: guide.version, tag: guide.tag, date: guide.date, md: `${guide.baseName}.md`, html: `${guide.baseName}.html`, pdf: `${guide.baseName}.pdf` }, null, 2)}\n`,
  );
  console.log(`使用教程已生成: ${guide.baseName}.{md,html}（HTML ${(Buffer.byteLength(html) / 1024).toFixed(1)} KiB）→ ${opts.out}`);
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  main().catch((err) => {
    console.error(err.message ?? err);
    process.exit(1);
  });
}
