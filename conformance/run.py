#!/usr/bin/env python3
"""Run the conformance vectors against a command. README.md in this folder gives the vector format."""
import argparse
import base64
from concurrent.futures import ThreadPoolExecutor
import hashlib
import json
from pathlib import Path
import shlex
import subprocess
import sys

HERE = Path(__file__).resolve().parent
# The inputs of each operation. README.md gives the clauses.
INPUTS = {'check': ['declaration', 'graph', 'table'],
          'start': ['activation', 'declaration', 'graph', 'table', 'scripts', 'calculations', 'services'],
          'intake': ['declaration', 'graph', 'table', 'event'],
          'view': ['declaration', 'graph', 'table', 'state', 'view'],
          'reply': ['declaration', 'graph', 'table', 'state', 'event'],
          'display': ['declaration', 'graph', 'table', 'state', 'event'],
          'release': ['declaration', 'graph', 'table', 'state', 'event', 'record', 'key'],
          'edit': ['declaration', 'graph', 'table', 'edit'],
          'context': ['declaration', 'graph', 'table', 'state', 'event', 'call', 'sources'],
          'model-output': ['declaration', 'graph', 'table', 'state', 'event', 'call', 'output'],
          'screen': ['rules', 'text'],
          'seal': ['store', 'key', 'content'],
          'check-seal': ['store', 'key', 'mark', 'content'],
          'restore': ['cause', 'state', 'records', 'last', 'time', 'key'],
          'pass': ['declaration', 'graph', 'table', 'state', 'event', 'calls'],
          'pass-2': ['declaration', 'graph', 'table', 'state', 'event', 'calls', 'key'],
          'pass-3': ['declaration', 'graph', 'table', 'state', 'event', 'calls', 'key'],
          'replay': ['files', 'events', 'records'],
          'replay-2': ['files', 'events', 'records', 'after', 'keys'],
          'withdraw': ['declaration', 'graph', 'table', 'state', 'event', 'records', 'queued', 'key'],
          'replay-3': ['files', 'events', 'records', 'after', 'sourced', 'keys'],
          'replay-4': ['files', 'last', 'events', 'records', 'keys', 'starts', 'start_keys']}
# H-2: a start with no activation record has no input activation. H-6 and Q-13: a start can have no input calculations
# and no input services.
OPTIONAL = {'start': {'activation', 'calculations', 'services'}}
# Y-2, Y-11, G-4 and G-9: these inputs are arrays of inputs.
LISTS = {'files', 'events', 'records', 'keys', 'queued', 'starts', 'start_keys'}
FORMS = ['file', 'text', 'base64', 'json', 'parts']


class SetError(Exception):
    """A fault of the vector set or of the command line. It is not a fault of the implementation."""


def strict_object(pairs):
    names = [name for name, _ in pairs]
    if len(names) != len(set(names)):
        raise ValueError('an object has one member name two times')
    return dict(pairs)


def refuse_constant(name):
    raise ValueError('not a JSON value: ' + name)


def load_json(text):
    """Read JSON, and refuse a second member with one name and the values NaN and Infinity."""
    return json.loads(text, object_pairs_hook=strict_object, parse_constant=refuse_constant)


def fixture_bytes(spec, root):
    name = spec['file']
    if not isinstance(name, str) or Path(name).is_absolute() or '..' in Path(name).parts:
        raise SetError('a file path must be relative and in the set: %r' % (name,))
    path = root / name
    # A link in the path can go out of the set.
    if path.is_symlink() or not path.is_file() or root.resolve() not in path.resolve().parents:
        raise SetError('not a regular file of the set: ' + name)
    data = path.read_bytes()
    digest = hashlib.sha256(data).hexdigest()
    if digest != spec.get('sha256'):
        raise SetError('%s has the sha256 %s, and the vector gives %s' % (name, digest, spec.get('sha256')))
    return data


def parts_text(parts):
    if not isinstance(parts, list):
        raise ValueError('parts must be an array')
    text = []
    for part in parts:
        if isinstance(part, str):
            text.append(part)
            continue
        # '#' in the repeated string is the index, from 1 to the count, as 4 digits.
        if not isinstance(part, dict) or set(part) != {'repeat', 'count', 'separator'} \
                or type(part['count']) is not int or not 0 <= part['count'] <= 9999:
            raise ValueError('a repeat object has the members repeat, count and separator, and a count from 0 to 9999')
        items = [part['repeat'].replace('#', '%04d' % index) for index in range(1, part['count'] + 1)]
        text.append(part['separator'].join(items))
    return ''.join(text)


def input_bytes(spec, root=HERE):
    """Give the exact bytes of one input of a vector."""
    forms = [form for form in FORMS if form in spec] if isinstance(spec, dict) else []
    if len(forms) != 1 or set(spec) - set(FORMS) - {'sha256', 'pad_to'}:
        raise SetError('an input must be an object with exactly one form of %s' % ', '.join(FORMS))
    form = forms[0]
    if ('sha256' in spec) != (form == 'file') or ('pad_to' in spec and form in ('base64', 'json')):
        raise SetError('sha256 is for the form file, and pad_to is for the forms file, text and parts')
    try:
        if form == 'file':
            data = fixture_bytes(spec, root)
        elif form == 'text':
            data = spec['text'].encode('utf-8')
        elif form == 'base64':
            data = base64.b64decode(spec['base64'], validate=True)
        elif form == 'json':
            data = json.dumps(spec['json'], ensure_ascii=False, separators=(',', ':')).encode('utf-8')
        else:
            data = parts_text(spec['parts']).encode('utf-8')
    except (AttributeError, KeyError, TypeError, ValueError) as error:
        raise SetError('an input of the form %s is not valid: %s' % (form, error))
    if 'pad_to' in spec:
        if type(spec['pad_to']) is not int or spec['pad_to'] < len(data):
            raise SetError('pad_to must be a number of bytes that is not smaller than the input')
        data += b' ' * (spec['pad_to'] - len(data))
    return data


def call_input(name, spec, root=HERE):
    """Give one input of the call as base64, or as an array of base64 strings for an input of replay."""
    if name in LISTS:
        if not isinstance(spec, list):
            raise SetError('the input %s must be an array of inputs' % name)
        return [base64.b64encode(input_bytes(item, root)).decode('ascii') for item in spec]
    return base64.b64encode(input_bytes(spec, root)).decode('ascii')


def record_codes(expected):
    """Give the codes of X-7 in the expected pass record (README.md, Vector)."""
    record = expected.get('record') if isinstance(expected, dict) else None
    if not isinstance(record, dict):
        return []
    codes = [entry.get('code') for entry in record.get('admission', []) if isinstance(entry, dict)]
    codes += [record[name].get('code') for name in ('action', 'suggestion', 'period', 'reply', 'display', 'agreement', 'disclosure') if isinstance(record.get(name), dict)]
    codes += record.get('codes', []) if isinstance(record.get('codes'), list) else []
    return [code for code in codes if code is not None]


def load_vectors(root=HERE):
    """Read each vector file of the set, in the order of the paths, and check its members."""
    vectors = []
    for path in sorted((root / 'vectors').glob('*/*.json')):
        name = path.relative_to(root).as_posix()
        try:
            vector = load_json(path.read_text(encoding='utf-8'))
        except (OSError, ValueError) as error:
            raise SetError('%s: %s' % (name, error))
        operation = vector.get('operation') if isinstance(vector, dict) else None
        expected = vector.get('expected') if isinstance(vector, dict) else None
        if operation not in INPUTS or not isinstance(expected, dict):
            raise SetError(name + ': a vector needs an operation and an expected result')
        if expected.get('status') not in ('ok', 'refused'):
            raise SetError(name + ': the expected status must be ok or refused')
        paired = expected['status'] == 'refused' or bool(record_codes(expected))
        members = {'id', 'clauses', 'title', 'operation', 'expected'} | set(INPUTS[operation]) | ({'pair'} if paired else set())
        if not members - OPTIONAL.get(operation, set()) <= set(vector) <= members:
            raise SetError('%s: the members must be %s' % (name, ', '.join(sorted(members))))
        if vector['id'] != path.stem or not isinstance(vector['title'], str):
            raise SetError(name + ': the id must be the file name, and the title must be a string')
        if paired and not isinstance(vector['pair'], str):
            raise SetError(name + ': the pair must be the id of a vector')
        clauses = vector['clauses']
        if not isinstance(clauses, list) or not clauses or not all(isinstance(clause, str) for clause in clauses):
            raise SetError(name + ': clauses must be an array of one or more clause IDs')
        vector['folder'] = path.parent.name
        vectors.append(vector)
    ids = [vector['id'] for vector in vectors]
    if not ids:
        raise SetError('the set has no vector')
    if len(ids) != len(set(ids)):
        raise SetError('two vectors have the same id: %s' % sorted(x for x in set(ids) if ids.count(x) > 1))
    return vectors


def without_detail(value, top=True):
    """Remove the member detail of a result (X-4) and of each result of vazhi in it (vazhi X-6)."""
    if isinstance(value, dict):
        out = {}
        for name, item in value.items():
            if name == 'detail' and top and isinstance(item, str):
                continue
            out[name] = without_detail(item, name == 'vazhi' and isinstance(item, dict))
        return out
    if isinstance(value, list):
        return [without_detail(item, False) for item in value]
    return value


def run_vector(vector, command, timeout, root=HERE):
    """Start the command for one vector. Give None for a pass, or the reason and the result for a fail."""
    call = {'operation': vector['operation']}
    for name in INPUTS[vector['operation']]:
        if name in vector:
            call[name] = call_input(name, vector[name], root)
    try:
        done = subprocess.run(command, input=json.dumps(call).encode('ascii'), capture_output=True, timeout=timeout)
    except subprocess.TimeoutExpired:
        return {'reason': 'the command did not end in %s seconds' % timeout}
    except OSError as error:
        raise SetError('the command did not start: %s' % error)
    if done.returncode != 0:
        return {'reason': 'the command ended with the exit code %d' % done.returncode}
    try:
        actual = load_json(done.stdout.decode('utf-8'))
    except (ValueError, RecursionError):
        return {'reason': 'the output is not one strict JSON value'}
    if not isinstance(actual, dict):
        return {'reason': 'the result is not an object', 'actual': actual}
    if not same(without_detail(actual), vector['expected']):
        return {'reason': 'the result is not equal to the expected result', 'actual': actual}
    return None


def same(actual, expected):
    """Compare two JSON values. A string is equal only to a string, so 1 is not equal to true."""
    if type(actual) is not type(expected):
        return False
    if isinstance(expected, dict):
        return set(actual) == set(expected) and all(same(actual[name], expected[name]) for name in expected)
    if isinstance(expected, list):
        return len(actual) == len(expected) and all(same(a, b) for a, b in zip(actual, expected))
    return actual == expected


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--command', required=True, help='the command of the implementation, with its arguments')
    parser.add_argument('--set', default=str(HERE), help='the folder of the vector set')
    parser.add_argument('--out', help='write the JSON result to this file, not to the standard output')
    parser.add_argument('--timeout', type=float, default=60, help='the time limit of one vector, in seconds')
    parser.add_argument('--jobs', type=int, default=1, help='the number of vectors that run at the same time')
    args = parser.parse_args(argv)
    try:
        command = shlex.split(args.command)
        if not command:
            raise SetError('the command is empty')
        passed, failed = [], []
        vectors = load_vectors(Path(args.set))
        with ThreadPoolExecutor(max_workers=args.jobs) as pool:
            faults = list(pool.map(lambda vector: run_vector(vector, command, args.timeout, Path(args.set)), vectors))
        for vector, fault in zip(vectors, faults):
            if fault is None:
                passed.append(vector['id'])
            else:
                failed.append({'id': vector['id'], **fault})
    except (SetError, ValueError) as error:
        print('conformance: %s' % error, file=sys.stderr)
        return 2
    result = json.dumps({'command': command, 'total': len(passed) + len(failed), 'passed': passed, 'failed': failed}, indent=2)
    if args.out:
        Path(args.out).write_text(result + '\n', encoding='utf-8')
    else:
        print(result)
    print('conformance: %d of %d vectors passed' % (len(passed), len(passed) + len(failed)), file=sys.stderr)
    for entry in failed:
        print('conformance: failed %s: %s' % (entry['id'], entry['reason']), file=sys.stderr)
    return 1 if failed else 0


if __name__ == '__main__':
    sys.exit(main())
