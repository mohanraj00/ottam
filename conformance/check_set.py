#!/usr/bin/env python3
"""Check the vector set against SPEC.md, with no implementation. README.md in this folder gives the rules."""
import argparse
import json
from pathlib import Path
import re
import sys

sys.path.insert(0, str(Path(__file__).resolve().parent))
from run import HERE, INPUTS, SetError, call_input, load_vectors, record_codes  # noqa: E402

CLAUSE = re.compile(r'^\*\*([A-Z]-[0-9]+)\.\*\*', flags=re.MULTILINE)


def table_codes(text, start, end):
    """Give the codes in the first column of the table between two clauses."""
    table = text.split('**%s.**' % start, 1)[1].split('**%s.**' % end, 1)[0]
    return re.findall(r'^\| `([a-z-]+)` \|', table, flags=re.MULTILINE)


def unlisted_clauses(readme):
    """Give the clauses of the table 'Clauses with no vector' of README.md."""
    section = readme.split('## Clauses with no vector', 1)[1] if '## Clauses with no vector' in readme else ''
    rows = re.findall(r'^\| ([A-Z]-[0-9]+(?:, [A-Z]-[0-9]+)*) \|', section, flags=re.MULTILINE)
    return [clause for row in rows for clause in row.split(', ')]


def check(root, spec_path, complete):
    text = spec_path.read_text(encoding='utf-8')
    clauses = CLAUSE.findall(text)
    reasons = table_codes(text, 'X-6', 'X-7')
    record_set = table_codes(text, 'X-7', 'N-1')
    readme = root / 'README.md'
    unlisted = unlisted_clauses(readme.read_text(encoding='utf-8')) if readme.is_file() else []
    try:
        vectors = load_vectors(root)
    except SetError as error:
        return {'passed': False, 'errors': [str(error)]}
    by_id = {vector['id']: vector for vector in vectors}
    errors = ['README.md: %s is not a clause of SPEC.md' % x for x in unlisted if x not in clauses]
    for vector in vectors:
        name, expected = vector['id'], vector['expected']
        for part in INPUTS[vector['operation']]:
            if part in vector:
                try:
                    call_input(part, vector[part], root)
                except SetError as error:
                    errors.append('%s: %s: %s' % (name, part, error))
        errors += ['%s: %s is not a clause of SPEC.md' % (name, x) for x in vector['clauses'] if x not in clauses]
        errors += ['%s: %s is in the table of clauses with no vector' % (name, x) for x in vector['clauses'] if x in unlisted]
        tested = record_codes(expected)
        errors += ['%s: %s is not a code of X-7' % (name, x) for x in tested if x not in record_set]
        if expected['status'] == 'refused':
            if expected.get('reason') not in reasons:
                errors.append('%s: %s is not a reason code of X-6' % (name, expected.get('reason')))
            tested = [expected.get('reason')]
        if 'pair' in vector:
            pair = by_id.get(vector['pair'])
            if pair is None or pair['operation'] != vector['operation'] or pair['expected']['status'] != 'ok':
                errors.append('%s: the pair must be a vector of the same operation with the status ok' % name)
            elif set(tested) & set(record_codes(pair['expected'])):
                errors.append('%s: the pair %s has the same code' % (name, pair['id']))
    cited = {clause for vector in vectors for clause in vector['clauses']}
    refused = {vector['expected'].get('reason') for vector in vectors if vector['expected']['status'] == 'refused'}
    recorded = {code for vector in vectors for code in record_codes(vector['expected'])}
    missing = {'clauses_without_vector': [x for x in clauses if x not in cited and x not in unlisted],
               'reason_codes_without_refusal': [x for x in reasons if x not in refused],
               'record_codes_without_vector': [x for x in record_set if x not in recorded]}
    if complete:
        errors += ['%s: %s' % (name, ', '.join(values)) for name, values in missing.items() if values]
    folders = {}
    for vector in vectors:
        folders[vector['folder']] = folders.get(vector['folder'], 0) + 1
    return {'passed': not errors, 'vectors': len(vectors), 'by_folder': folders, **missing, 'errors': errors,
            'scope': 'The form of the set and its cover of SPEC.md only. No result of an implementation.'}


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--set', default=str(HERE), help='the folder of the vector set')
    parser.add_argument('--spec', default=str(HERE.parent / 'SPEC.md'), help='the specification file')
    parser.add_argument('--complete', action='store_true',
                        help='fail if a reason code, a code of X-7 or a clause that README.md does not list has no vector')
    args = parser.parse_args(argv)
    try:
        report = check(Path(args.set), Path(args.spec), args.complete)
    except (SetError, OSError, IndexError) as error:
        report = {'passed': False, 'errors': [str(error)]}
    print(json.dumps(report, indent=2))
    return 0 if report['passed'] else 1


if __name__ == '__main__':
    sys.exit(main())
