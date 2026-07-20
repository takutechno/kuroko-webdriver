import fs from 'fs/promises';

const url = process.argv[2];
const outDir = process.argv[3] || '/tmp/kwd-bench';
const runId = process.argv[4] || '1';

if (!url) {
  console.error('Usage: playwright_capture.mjs <url> <outDir> [runId]');
  process.exit(1);
}

let chromium;
try {
  ({ chromium } = await import('playwright'));
} catch (e) {
  console.error('Playwright not installed. Run: npm i -D playwright');
  process.exit(2);
}

const browser = await chromium.launch({
  headless: true,
  args: [
    '--no-sandbox',
    '--disable-dev-shm-usage',
    '--disable-blink-features=AutomationControlled',
  ],
});
const page = await browser.newPage({
  userAgent:
    'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/123.0.0.0 Safari/537.36',
});

async function gotoWithFallback() {
  try {
    await page.goto(url, { waitUntil: 'load', timeout: 60000 });
    return;
  } catch (e) {
    // fallback: DOMContentLoaded
    await page.goto(url, { waitUntil: 'domcontentloaded', timeout: 60000 });
  }
}

try {
  await gotoWithFallback();
  try {
    await page.waitForLoadState('networkidle', { timeout: 15000 });
  } catch {
    // ignore networkidle timeout
  }

  const html = await page.content();
  const text = await page.evaluate(() => document.body?.innerText || '');

  await fs.writeFile(`${outDir}/playwright-html-${runId}.html`, html, 'utf8');
  await fs.writeFile(`${outDir}/playwright-text-${runId}.txt`, text, 'utf8');
} finally {
  await browser.close();
}
