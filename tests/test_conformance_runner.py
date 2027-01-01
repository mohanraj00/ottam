"""Tests of the conformance runner and of the set check, with a toy set and toy commands."""
import base64
import json
from pathlib import Path
import sys
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / 'conformance'))
import check_set  # noqa: E402
import run  # noqa: E402

OK = {'status': 'ok', 'version': '1'}
REFUSED = {'status': 'refused', 'reason': 'invalid-json', 'input': 'declaration'}
SPEC = ('**X-6.** Codes.\n\n| Reason code | When |\n|---|---|\n| `invalid-json` | Not JSON. |\n'
        '| `unknown-part` | A part. |\n\n**X-7.** Codes.\n\n| Code | When |\n|---|---|\n'
        '| `out-of-range` | Not in the range. |\n\n**N-1.** Text.\n\n**N-2.** Text.\n\n**H-2.** Text.\n')
# N-3 has a rule for the tool and a duty of the owner. The duty has a line break.
DUTIES = ('\n**N-3.** The tool MUST count. The owner MUST\nkeep the key.\n\nNote: The owner has a copy.\n\n'
          '**N-4.** The owner MUST pay.\n\n## Next\n\nThe owner MUST wait.\n')
DUTY = {'party': 'owner', 'text': 'The owner MUST keep the key.', 'reason': 'The tool cannot see the key.'}
# A toy command: it keeps the call in a file, then gives the text of its second argument as the result.
TOY = 'import sys; open(sys.argv[1], "wb").write(sys.stdin.buffer.read()); print(sys.argv[2])'


class SetTest(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.root = Path(self.temp.name)
        (self.root / 'vectors' / '01-toy').mkdir(parents=True)
        (self.root / 'SPEC.md').write_text(SPEC, encoding='utf-8')
        (self.root / 'tests').mkdir()
        self.map({})
        self.vector('passes', OK)
        self.vector('refuses', REFUSED, pair='passes')

    def tearDown(self):
        self.temp.cleanup()

    def vector(self, name, expected, operation='check', **more):
        vector = {'id': name, 'clauses': ['N-1'], 'title': 'A toy vector.', 'operation': operation,
                  'expected': expected}
        for part in run.INPUTS[operation]:
            vector[part] = [{'text': '{}'}] if part in run.LISTS else {'text': '{}'}
        vector.update(more)
        (self.root / 'vectors' / '01-toy' / (name + '.json')).write_text(json.dumps(vector), encoding='utf-8')

    def map(self, entries, **more):
        text = json.dumps({'version': 1, 'requirements': entries, **more})
        (self.root / 'tests' / 'requirements.json').write_text(text, encoding='utf-8')

    def run_set(self, output):
        out = self.root / 'result.json'
        command = '%s -B -c %r %s %r' % (sys.executable, TOY, self.root / 'call.json', output)
        code = run.main(['--command', command, '--set', str(self.root), '--out', str(out)])
        return code, json.loads(out.read_text(encoding='utf-8')) if out.exists() else None

    def check(self, complete=False):
        return check_set.check(self.root, self.root / 'SPEC.md', complete)

    def test_one_vector_fails(self):
        code, result = self.run_set(json.dumps(dict(OK, detail='a note')))
        self.assertEqual(code, 1)
        self.assertEqual(result['passed'], ['passes'])
        self.assertEqual([x['id'] for x in result['failed']], ['refuses'])
        self.assertEqual(result['failed'][0]['actual'], dict(OK, detail='a note'))

    def test_each_vector_passes(self):
        (self.root / 'vectors' / '01-toy' / 'refuses.json').unlink()
        self.assertEqual(self.run_set(json.dumps(OK))[0], 0)

    def test_jobs_gives_the_same_result(self):
        command = '%s -B %s' % (sys.executable, ROOT / 'conformance' / 'null.py')
        results = []
        for jobs in ('1', '4'):
            out = self.root / ('jobs-%s.json' % jobs)
            self.assertEqual(run.main(['--command', command, '--set', str(self.root), '--jobs', jobs, '--out', str(out)]), 1)
            results.append(json.loads(out.read_text(encoding='utf-8')))
        self.assertEqual(len(results[0]['failed']), 2)
        self.assertEqual(results[0], results[1])

    def test_the_null_implementation_fails_each_vector(self):
        out = self.root / 'result.json'
        code = run.main(['--command', '%s -B %s' % (sys.executable, ROOT / 'conformance' / 'null.py'),
                         '--set', str(self.root), '--out', str(out)])
        result = json.loads(out.read_text(encoding='utf-8'))
        self.assertEqual(code, 1)
        self.assertEqual(result['passed'], [])
        self.assertEqual(sorted(x['id'] for x in result['failed']), ['passes', 'refuses'])

    def test_the_call_has_the_bytes_as_base64(self):
        self.vector('starts', OK, operation='start', scripts={'json': ['renew']})
        self.vector('replays', OK, operation='replay', events=[{'text': 'a'}, {'text': 'b'}])
        self.run_set(json.dumps(OK))
        # The toy command keeps the last call. The vectors run in the order of their paths.
        call = json.loads((self.root / 'call.json').read_text(encoding='utf-8'))
        self.assertEqual(call['operation'], 'start')
        self.assertEqual(base64.b64decode(call['scripts']), b'["renew"]')
        self.assertEqual(base64.b64decode(call['activation']), b'{}')

    def test_a_start_with_no_activation_has_no_member(self):
        self.vector('starts', OK, operation='start')
        vector = json.loads((self.root / 'vectors' / '01-toy' / 'starts.json').read_text(encoding='utf-8'))
        del vector['activation']
        (self.root / 'vectors' / '01-toy' / 'starts.json').write_text(json.dumps(vector), encoding='utf-8')
        self.run_set(json.dumps(OK))
        call = json.loads((self.root / 'call.json').read_text(encoding='utf-8'))
        self.assertNotIn('activation', call)

    def test_detail_of_a_vazhi_result_is_ignored(self):
        expected = dict(REFUSED, vazhi={'status': 'refused', 'reason': 'cycle'})
        self.vector('refuses', expected, pair='passes')
        actual = dict(expected, detail='x', vazhi={'status': 'refused', 'reason': 'cycle', 'detail': 'y'})
        code, result = self.run_set(json.dumps(actual))
        self.assertEqual([x['id'] for x in result['failed']], ['passes'])

    def test_detail_in_other_data_is_compared(self):
        self.vector('passes', dict(OK, state={'body': {'detail': 'a'}}))
        code, result = self.run_set(json.dumps(dict(OK, state={'body': {}})))
        self.assertIn('passes', [x['id'] for x in result['failed']])

    def test_the_set_check_passes(self):
        report = self.check()
        self.assertTrue(report['passed'], report['errors'])

    def test_a_vector_with_no_clause_id_fails(self):
        self.vector('passes', OK, clauses=[])
        report = self.check()
        self.assertFalse(report['passed'])
        self.assertIn('clauses must be an array of one or more clause IDs', report['errors'][0])

    def test_a_vector_with_no_member_clauses_fails(self):
        path = self.root / 'vectors' / '01-toy' / 'passes.json'
        vector = json.loads(path.read_text(encoding='utf-8'))
        del vector['clauses']
        path.write_text(json.dumps(vector), encoding='utf-8')
        self.assertFalse(self.check()['passed'])

    def test_an_unknown_clause_fails(self):
        self.vector('passes', OK, clauses=['N-9'])
        self.assertIn('passes: N-9 is not a clause of SPEC.md', self.check()['errors'])

    def test_a_refusal_with_no_pair_fails(self):
        self.vector('refuses', REFUSED)
        self.assertFalse(self.check()['passed'])

    def test_a_pair_that_is_a_refusal_fails(self):
        self.vector('refuses-too', dict(REFUSED, reason='unknown-part'), pair='refuses')
        self.assertIn('refuses-too: the pair must be a vector of the same operation with the status ok',
                      self.check()['errors'])

    def test_a_record_code_needs_a_pair_without_the_code(self):
        record = {'admission': [{'result': 'refused', 'code': 'out-of-range'}], 'codes': []}
        self.vector('pass-ok', {'status': 'ok', 'record': {'codes': []}}, operation='pass')
        self.vector('pass-code', {'status': 'ok', 'record': record}, operation='pass', pair='pass-code-too')
        self.vector('pass-code-too', {'status': 'ok', 'record': record}, operation='pass', pair='pass-ok')
        self.assertEqual(self.check()['errors'], ['pass-code: the pair pass-code-too has the same code'])

    def test_an_unknown_record_code_fails(self):
        record = {'codes': ['lost']}
        self.vector('pass-code', {'status': 'ok', 'record': record}, operation='pass', pair='passes')
        self.assertIn('pass-code: lost is not a code of X-7', self.check()['errors'])

    def test_complete_finds_each_code_and_clause_with_no_vector(self):
        report = self.check(complete=True)
        self.assertEqual(report['reason_codes_without_refusal'], ['unknown-part'])
        self.assertEqual(report['record_codes_without_vector'], ['out-of-range'])
        self.assertEqual(report['clauses_without_test'], ['X-6', 'X-7', 'N-2', 'H-2'])
        self.assertFalse(report['passed'])

    def complete_map(self):
        """Give a map with which the toy set is complete. Only N-1 has a vector."""
        spec = SPEC.replace('| `unknown-part` | A part. |\n', '').replace('| `out-of-range` | Not in the range. |\n', '')
        (self.root / 'SPEC.md').write_text(spec, encoding='utf-8')
        (self.root / 'tests' / 'test_toy.py').write_text('def helper():\n    pass\n\n\ndef test_toy():\n    pass\n', encoding='utf-8')
        exception = {'reason': 'No test can show it.', 'issue': '#12'}
        tests = [{'tier': 'unit', 'test': 'tests/test_toy.py::test_toy'}, {'tier': 'vector', 'test': 'passes'}]
        return {'X-6': exception, 'X-7': exception, 'H-2': exception,
                'N-2': {'tests': tests, 'fault': 'A wrong text. The comparison fails.'}}

    def test_the_map_completes_the_set(self):
        self.map(self.complete_map())
        report = self.check(complete=True)
        self.assertEqual((report['passed'], report['errors']), (True, []))
        self.assertEqual(report['requirements'], {'total': 5, 'cited_only': 1, 'with_test_entry': 1, 'exceptions': 3, 'duties': 0, 'only_duty': 0})

    def test_an_entry_replaces_the_citation(self):
        entries = self.complete_map()
        self.map(dict(entries, **{'N-1': entries['N-2']}))
        self.assertEqual(self.check(complete=True)['requirements'],
                         {'total': 5, 'cited_only': 0, 'with_test_entry': 2, 'exceptions': 3, 'duties': 0, 'only_duty': 0})

    def test_a_clause_with_no_vector_and_no_entry_fails(self):
        entries = self.complete_map()
        del entries['N-2']
        self.map(entries)
        self.assertEqual(self.check(complete=True)['errors'], ['clauses_without_test: N-2'])

    def test_each_fault_of_an_entry_is_found(self):
        entries = self.complete_map()
        test = {'tier': 'unit', 'test': 'tests/test_toy.py::test_toy'}

        def with_test(**change):
            return {'tests': [dict(test, **change)], 'fault': 'A fault.'}
        faults = [({'reason': 'A reason.'}, 'the members must be'), ({'issue': '#1'}, 'the members must be'),
                  ({'tests': [test]}, 'the members must be'), ({'fault': 'A fault.'}, 'the members must be'),
                  ({'tests': [test], 'fault': 'A fault.', 'issue': '#1'}, 'the members must be'), ('#1', 'the members must be'),
                  ({'reason': ' ', 'issue': '#1'}, 'an exception needs'), ({'reason': 'A reason.', 'issue': '12'}, 'an exception needs'),
                  ({'reason': 'A reason.', 'issue': 12}, 'an exception needs'),
                  ({'tests': [test], 'fault': ''}, 'the fault must be'), ({'tests': [], 'fault': 'A fault.'}, 'tests must be'),
                  ({'tests': [{'test': 'passes'}], 'fault': 'A fault.'}, 'a test needs'), (with_test(tier='other'), 'a test needs'),
                  (with_test(tier=[]), 'a test needs'), (with_test(test=5), 'a test needs'),
                  (with_test(test='tests/test_toy.py::test_other'), 'does not exist'), (with_test(test='tests/none.py::test_toy'), 'does not exist'),
                  (with_test(test='tests/test_toy.py::helper'), 'does not exist'), (with_test(test='tests/test_toy.py'), 'does not exist'),
                  (with_test(test='../tests/test_toy.py::test_toy'), 'does not exist'), (with_test(tier='vector', test='none'), 'does not exist')]
        for entry, message in faults:
            with self.subTest(entry=entry):
                self.map(dict(entries, **{'N-2': entry}))
                errors = self.check(complete=True)['errors']
                self.assertEqual(len(errors), 1, errors)
                self.assertIn('N-2: ', errors[0])
                self.assertIn(message, errors[0])

    def duty_map(self):
        """Give a complete map with a clause that has a part for the tool and a duty, and a clause with only a duty."""
        entries = self.complete_map()
        spec = self.root / 'SPEC.md'
        spec.write_text(spec.read_text(encoding='utf-8') + DUTIES, encoding='utf-8')
        return dict(entries, **{'N-3': dict(entries['N-2'], duty=DUTY), 'N-4': {'duty': dict(DUTY, text='The owner MUST pay.')}})

    def test_a_duty_completes_the_set(self):
        entries = self.duty_map()
        self.map(entries)
        report = self.check(complete=True)
        self.assertEqual(report['errors'], [])
        self.assertEqual(report['requirements'], {'total': 7, 'cited_only': 1, 'with_test_entry': 2, 'exceptions': 3,
                                                  'duties': 2, 'only_duty': 1})
        # An entry can have a duty with an exception, or the three forms.
        for entry in (dict(entries['H-2'], duty=DUTY), dict(entries['N-3'], **entries['H-2'])):
            self.map(dict(entries, **{'N-3': entry}))
            self.assertEqual(self.check(complete=True)['errors'], [])
        del entries['N-4']
        self.map(entries)
        self.assertEqual(self.check(complete=True)['errors'], ['clauses_without_test: N-4'])

    def test_each_fault_of_a_duty_is_found(self):
        entries = self.duty_map()
        members, text = 'a duty needs', 'is not in the clause'
        faults = [({name: value for name, value in DUTY.items() if name != missing}, members) for missing in DUTY]
        faults += [(dict(DUTY, **{empty: ' '}), members) for empty in DUTY]
        faults += [(dict(DUTY, issue='#1'), members), ('The owner MUST keep the key.', members), (dict(DUTY, text=5), members),
                   (dict(DUTY, text='The owner MUST sell the key.'), text),
                   # The sentence of a different clause, of a note, and of the text after the next heading.
                   (dict(DUTY, text='The owner MUST pay.'), text), (dict(DUTY, text='The owner has a copy.'), text),
                   (dict(DUTY, text='The owner MUST wait.'), text),
                   (dict(DUTY, text='The tool MUST count. The owner MUST keep the key.'), 'is the complete clause')]
        for duty, message in faults:
            with self.subTest(duty=duty):
                self.map(dict(entries, **{'N-3': dict(entries['N-3'], duty=duty)}))
                errors = self.check(complete=True)['errors']
                self.assertEqual(len(errors), 1, errors)
                self.assertIn('N-3: ', errors[0])
                self.assertIn(message, errors[0])

    def test_an_entry_for_an_unknown_clause_fails(self):
        entries = self.complete_map()
        self.map(dict(entries, **{'N-9': entries['X-6']}))
        self.assertEqual(self.check(complete=True)['errors'], ['requirements.json: N-9 is not a clause of SPEC.md'])

    def test_a_map_that_is_not_valid_fails(self):
        path = self.root / 'tests' / 'requirements.json'
        for text in ['', '[]', '{"version":1}', '{"version":2,"requirements":{}}', '{"version":true,"requirements":{}}',
                     '{"version":1,"requirements":[]}', '{"version":1,"requirements":{"N-1":{},"N-1":{}}}']:
            path.write_text(text, encoding='utf-8')
            with self.assertRaises(run.SetError, msg=text):
                self.check()
        path.unlink()
        with self.assertRaises(run.SetError):
            self.check()

    def test_a_wrong_file_digest_is_a_fault_of_the_set(self):
        (self.root / 'fixture.json').write_text('{}', encoding='utf-8')
        self.vector('passes', OK, graph={'file': 'fixture.json', 'sha256': '0' * 64})
        self.assertEqual(self.run_set(json.dumps(OK))[0], 2)
        self.assertIn('passes: graph: ', '\n'.join(self.check()['errors']))

    def test_a_padded_input_and_a_repeat(self):
        self.assertEqual(run.input_bytes({'text': 'ab', 'pad_to': 4}), b'ab  ')
        parts = {'parts': ['[', {'repeat': '"f#"', 'count': 2, 'separator': ','}, ']']}
        self.assertEqual(run.input_bytes(parts), b'["f0001","f0002"]')


if __name__ == '__main__':
    unittest.main()
