#!/usr/bin/env python3
"""Makes the example page of the browser form as one file with each input inline.

Usage: make_page.py <ottam.wasm> <wasm_exec.js> <output.html> [--measure]. With --measure, the page does not start the program,
so measure.mjs can measure the first start. The page has the build, wasm_exec.js, ottam.js and the library
desk files, so it needs no network. The output is a generated file: keep it outside the checkout.
"""
import base64
from pathlib import Path
import sys

HERE = Path(__file__).resolve().parent
DESK = HERE.parents[1] / 'examples' / 'library-desk'


def page(wasm, wasm_exec, measure=False):
    text = (HERE / 'example' / 'page.html').read_text(encoding='utf-8')
    if measure:
        # The last script is the script of the desk.
        text = text[:text.rindex('<script>')] + '</body>\n</html>\n'
    scripts = {'@WASM_EXEC@': wasm_exec, '@OTTAM_JS@': (HERE / 'ottam.js').read_text(encoding='utf-8')}
    for marker, script in scripts.items():
        # The HTML parser ends a script element at the text "</script".
        if '</script' in script.lower():
            raise ValueError('%s has the text </script' % marker)
        text = text.replace(marker, script)
    data = {'@%s@' % name.upper(): (DESK / (name + '.json')).read_bytes() for name in ('activation', 'declaration', 'graph', 'table')}
    for marker, value in {'@WASM@': wasm, **data}.items():
        text = text.replace(marker, base64.b64encode(value).decode('ascii'))
    return text


def main(argv):
    measure = argv[3:] == ['--measure']
    if len(argv) != 3 + measure:
        print(__doc__, file=sys.stderr)
        return 2
    wasm, wasm_exec, out = argv[:3]
    Path(out).write_text(page(Path(wasm).read_bytes(), Path(wasm_exec).read_text(encoding='utf-8'), measure), encoding='utf-8')
    return 0


if __name__ == '__main__':
    sys.exit(main(sys.argv[1:]))
