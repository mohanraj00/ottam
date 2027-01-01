#!/usr/bin/env python3
"""Check the vector set against SPEC.md, with no implementation. README.md in this folder gives the rules."""
import argparse
import json
from pathlib import Path
import re
import sys

sys.path.insert(0, str(Path(__file__).resolve().parent))
from run import HERE, INPUTS, SetError, call_input, load_json, load_vectors, record_codes  # noqa: E402

CLAUSE = re.compile(r'^\*\*([A-Z]{1,2}-[0-9]+)\.\*\*', flags=re.MULTILINE)
# The tier vector names a vector of the set. The tier unit names a test function: <file>::<function>.
TIERS = ('vector', 'unit')


def table_codes(text, start, end):
    """Give the codes in the first column of the table between two clauses."""
    table = text.split('**%s.**' % start, 1)[1].split('**%s.**' % end, 1)[0]
    return re.findall(r'^\| `([a-z-]+)` \|', table, flags=re.MULTILINE)


def load_map(path):
    """Give the entries of the requirement map."""
    try:
        data = load_json(path.read_text(encoding='utf-8'))
    except (OSError, ValueError) as error:
        raise SetError('%s: %s' % (path.name, error))
    if not isinstance(data, dict) or set(data) != {'version', 'requirements'} or type(data['version']) is not int \
            or data['version'] != 1 or not isinstance(data['requirements'], dict):
        raise SetError(path.name + ': the map must have the version 1 and an object of requirements')
    return data['requirements']


def is_text(value):
    return isinstance(value, str) and value.strip() != ''


def has_test(tier, test, vector_ids, base):
    """Find the vector or the test function. This does not show that a job runs the test."""
    if tier == 'vector':
        return test in vector_ids
    name, _, function = test.partition('::')
    path = base / name
    if Path(name).is_absolute() or '..' in Path(name).parts or not path.is_file() or not function.lower().startswith('test'):
        return False
    text = path.read_text(encoding='utf-8', errors='replace')
    return re.search(r'^[ \t]*(?:def|func) %s\(' % re.escape(function), text, flags=re.MULTILINE) is not None


def clause_texts(text):
    """Give the normative text of each clause, with one space for each group of white space. The text of a clause ends
    at the next clause or heading. A paragraph that starts with Example or Note is not normative (SPEC.md, section 1)."""
    parts = re.split(r'^\*\*([A-Z]{1,2}-[0-9]+)\.\*\*', text, flags=re.MULTILINE)
    texts = {}
    for clause, body in zip(parts[1::2], parts[2::2]):
        paragraphs = re.split(r'\n[ \t]*\n', re.split(r'^#', body, flags=re.MULTILINE)[0])
        normative = [x for x in paragraphs if not x.lstrip().startswith(('Example', 'Note'))]
        texts[clause] = ' '.join(' '.join(normative).split())
    return texts


def tests_errors(entry, vector_ids, base):
    errors = [] if is_text(entry['fault']) else ['the fault must be a text']
    if not isinstance(entry['tests'], list) or not entry['tests']:
        return errors + ['tests must be an array of one or more tests']
    for test in entry['tests']:
        if not isinstance(test, dict) or set(test) != {'tier', 'test'} or test['tier'] not in TIERS or not is_text(test['test']):
            errors.append('a test needs a tier of %s and a test' % ', '.join(TIERS))
        elif not has_test(test['tier'], test['test'], vector_ids, base):
            errors.append('the test %s does not exist' % test['test'])
    return errors


def duty_errors(duty, clause_text):
    if not isinstance(duty, dict) or set(duty) != {'party', 'text', 'reason'} or not all(is_text(x) for x in duty.values()):
        return ['a duty needs a party, a text and a reason']
    text = ' '.join(duty['text'].split())
    if text not in clause_text:
        return ['the text of the duty is not in the clause']
    if text == clause_text and len(re.findall(r'\b(?:MUST|SHOULD)\b', clause_text)) > 1:
        return ['the text of the duty is the complete clause, and the clause has more than one MUST or SHOULD']
    return []


def map_errors(entries, texts, vector_ids, base):
    """Give the faults of the entries. An entry has one or more of three forms: tests and their fault, a reason and its
    issue, and a duty of another party."""
    errors = []
    for clause, entry in entries.items():
        if clause not in texts:
            errors.append('requirements.json: %s is not a clause of SPEC.md' % clause)
            continue
        members = set(entry) if isinstance(entry, dict) else set()
        forms = [form for form in ({'tests', 'fault'}, {'reason', 'issue'}, {'duty'}) if form <= members]
        if not forms or members != set().union(*forms):
            found = ['the members must be tests and fault, or reason and issue, or duty, or two or more of these forms']
        else:
            found = tests_errors(entry, vector_ids, base) if 'tests' in members else []
            if 'issue' in members and not (is_text(entry['reason']) and is_text(entry['issue'])
                                           and re.fullmatch('#[1-9][0-9]*', entry['issue'])):
                found.append('an exception needs a reason and an issue, for example #12')
            found += duty_errors(entry['duty'], texts[clause]) if 'duty' in members else []
        errors += ['requirements.json: %s: %s' % (clause, x) for x in found]
    return errors


def check(root, spec_path, complete):
    text = spec_path.read_text(encoding='utf-8')
    clauses = CLAUSE.findall(text)
    reasons = table_codes(text, 'X-6', 'X-7')
    record_set = table_codes(text, 'X-7', 'N-1')
    try:
        vectors = load_vectors(root)
    except SetError as error:
        return {'passed': False, 'errors': [str(error)]}
    by_id = {vector['id']: vector for vector in vectors}
    entries = load_map(spec_path.parent / 'tests' / 'requirements.json')
    errors = map_errors(entries, clause_texts(text), by_id, spec_path.parent)
    for vector in vectors:
        name, expected = vector['id'], vector['expected']
        for part in INPUTS[vector['operation']]:
            if part in vector:
                try:
                    call_input(part, vector[part], root)
                except SetError as error:
                    errors.append('%s: %s: %s' % (name, part, error))
        errors += ['%s: %s is not a clause of SPEC.md' % (name, x) for x in vector['clauses'] if x not in clauses]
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
    missing = {'clauses_without_test': [x for x in clauses if x not in cited and x not in entries],
               'reason_codes_without_refusal': [x for x in reasons if x not in refused],
               'record_codes_without_vector': [x for x in record_set if x not in recorded]}
    if complete:
        errors += ['%s: %s' % (name, ', '.join(values)) for name, values in missing.items() if values]
    # An entry replaces the citations of the vectors for its clause. An entry with two forms counts in each of them.
    forms = [set(entries[x]) if isinstance(entries[x], dict) else set() for x in clauses if x in entries]
    requirements = {'total': len(clauses), 'cited_only': sum(x in cited and x not in entries for x in clauses),
                    'with_test_entry': sum('tests' in x for x in forms), 'exceptions': sum('issue' in x for x in forms),
                    'duties': sum('duty' in x for x in forms), 'only_duty': sum(x == {'duty'} for x in forms)}
    folders = {}
    for vector in vectors:
        folders[vector['folder']] = folders.get(vector['folder'], 0) + 1
    return {'passed': not errors, 'vectors': len(vectors), 'by_folder': folders, 'requirements': requirements,
            **missing, 'errors': errors,
            'scope': 'The form of the set, and the citation, the test, the exception or the duty of each clause. It does not show '
                     'that a test observes its clause. No result of an implementation.'}


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--set', default=str(HERE), help='the folder of the vector set')
    parser.add_argument('--spec', default=str(HERE.parent / 'SPEC.md'), help='the specification file')
    parser.add_argument('--complete', action='store_true',
                        help='fail if a clause has no vector and no entry in the map, or if a code has no vector')
    args = parser.parse_args(argv)
    try:
        report = check(Path(args.set), Path(args.spec), args.complete)
    except (SetError, OSError, IndexError) as error:
        report = {'passed': False, 'errors': [str(error)]}
    print(json.dumps(report, indent=2))
    return 0 if report['passed'] else 1


if __name__ == '__main__':
    sys.exit(main())
