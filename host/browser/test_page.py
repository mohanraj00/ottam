"""The example page runs in a headless browser with no network and keeps no data in the browser.

The variables OTTAM_WASM and OTTAM_WASM_EXEC name the build and wasm_exec.js. OTTAM_BROWSER can name Chrome or Chromium.
"""
import html
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parent))
import make_page  # noqa: E402

BROWSERS = ['google-chrome', 'google-chrome-stable', 'chromium', 'chromium-browser', '/opt/pw-browsers/chromium',
            '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome']

# The driver does what a person does: it types, it presses and it reads the text of the page.
DRIVER = r"""
<pre id="result">waiting</pre>
<script>
(async function () {
  const at = (id) => document.getElementById(id);
  const seen = [];
  const requests = [];
  document.addEventListener('securitypolicyviolation', (event) => requests.push(event.blockedURI));
  async function until(check) {
    for (let i = 0; i < 2000 && !check(); i++) {
      await new Promise((done) => setTimeout(done, 5));
    }
    seen.push([at('message').textContent, [...document.querySelectorAll('#steps button')].map((b) => b.dataset.step)]);
  }
  async function press(button) {
    const before = at('message').textContent;
    button.click();
    await until(() => at('message').textContent !== before);
  }
  await until(() => at('message').textContent !== 'The page starts.');
  at('card').value = 'X';
  await press(at('save'));
  at('card').value = 'LIB0042';
  await press(at('save'));
  await new Promise((done) => setTimeout(done, 50));
  await press(document.querySelector('[data-step=renew-loan]'));
  await new Promise((done) => setTimeout(done, 50));
  await press(document.querySelector('[data-step=renew-loan]'));
  const stored = {local: localStorage.length, session: sessionStorage.length, cookie: document.cookie,
    databases: (await indexedDB.databases()).length, history: location.search + location.hash};
  at('result').textContent = JSON.stringify({seen, stored, requests, entries: performance.getEntriesByType('resource').length});
})().catch((error) => { document.getElementById('result').textContent = 'ERROR: ' + error.message; });
</script>
</body>
"""


def find_browser():
    name = os.environ.get('OTTAM_BROWSER')
    if name:
        return name
    for candidate in BROWSERS:
        path = shutil.which(candidate) or (candidate if Path(candidate).is_file() else None)
        if path:
            return path
    raise AssertionError('no browser: set OTTAM_BROWSER to Chrome or Chromium')


def run_page(text):
    with tempfile.TemporaryDirectory() as directory:
        page = Path(directory) / 'page.html'
        page.write_text(text, encoding='utf-8')
        arguments = [find_browser(), '--headless', '--disable-gpu', '--no-first-run', '--disable-extensions', '--disable-background-networking',
                     '--disable-sync', '--user-data-dir=' + str(Path(directory) / 'profile'),
                     # The network is off: each host name resolves to no address, and each request goes to a closed port.
                     '--host-resolver-rules=MAP * ~NOTFOUND', '--proxy-server=http://127.0.0.1:9',
                     '--virtual-time-budget=60000', '--dump-dom', page.as_uri()]
        # The sandbox of the browser needs user namespaces, which a CI host and the root user do not have. The page is a local
        # file that this test makes.
        if os.environ.get('CI') == 'true' or (hasattr(os, 'geteuid') and os.geteuid() == 0):
            arguments.insert(1, '--no-sandbox')
        done = subprocess.run(arguments, capture_output=True, timeout=120, check=False)
    if done.returncode != 0:
        raise AssertionError(done.stderr.decode('utf-8', 'replace')[-2000:])
    found = re.search(r'<pre id="result">(.*?)</pre>', done.stdout.decode('utf-8'), re.S)
    return html.unescape(found.group(1)) if found else 'the page has no result'


class PageTest(unittest.TestCase):
    def test_library_desk_page(self):
        text = make_page.page(Path(os.environ['OTTAM_WASM']).read_bytes(), Path(os.environ['OTTAM_WASM_EXEC']).read_text(encoding='utf-8'))
        self.assertEqual(text.count('</body>'), 1)
        result = json.loads(run_page(text.replace('</body>', DRIVER)))
        # The card number has 6 or more bytes, so the gate refuses the first one. The branch alone does not meet member-known.
        refusal, saved, started, again = result['seen'][1:]
        self.assertEqual(result['seen'][0], ['Ready.', []])
        self.assertEqual(refusal[0], 'Not saved: member.card_number (out-of-range).')
        self.assertEqual(saved[0], 'Saved.')
        self.assertEqual(started, ['Renew a loan: started.', ['renew-loan', 'reserve-book']])
        self.assertEqual(again[0], 'Renew a loan: refused (task-active).')
        self.assertEqual(result['stored'], {'local': 0, 'session': 0, 'cookie': '', 'databases': 0, 'history': ''})
        self.assertEqual((result['requests'], result['entries']), ([], 0))


if __name__ == '__main__':
    unittest.main()
