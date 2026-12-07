#!/usr/bin/env python3
"""Check desktop launcher selection and argv without opening real terminals."""
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

ROOT = Path(__file__).resolve().parent.parent
LAUNCHER = ROOT / 'packaging/asciianimal-launch'


class LauncherTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory(prefix='asciianimal-launch-')
        self.addCleanup(self.tmp.cleanup)
        self.directory = Path(self.tmp.name)
        self.record = self.directory / 'argv.json'
        self.env = {key: value for key, value in os.environ.items() if key not in
                    ('ASCIIANIMAL_TERMINAL', 'TERMINAL', 'XDG_CURRENT_DESKTOP')}
        self.env.update(PATH=str(self.directory), RECORD=str(self.record))

    def stub(self, name, body=None):
        path = self.directory / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(f'#!{sys.executable}\n' + (body or '''import json, os, sys
from pathlib import Path
Path(os.environ['RECORD']).write_text(json.dumps({
    'argv': sys.argv}))
'''))
        path.chmod(0o755)
        return str(path)

    def run_launcher(self, *args, code=0):
        result = subprocess.run(['/bin/bash', str(LAUNCHER), *args], env=self.env,
                                capture_output=True, text=True)
        self.assertEqual(result.returncode, code, result.stderr)
        return json.loads(self.record.read_text()) if self.record.exists() else result

    def test_explicit_terminals_preserve_arguments(self):
        for name, identity in [('kitty', '--class'), ('foot', '--app-id=asciianimal'),
                               ('alacritty', '--class'), ('xfce4-terminal', '--icon=asciianimal'),
                               ('konsole', 'Icon=asciianimal'), ('gnome-terminal', '--'),
                               ('custom terminal', '-e')]:
            with self.subTest(name=name):
                terminal = self.stub(name)
                self.env['ASCIIANIMAL_TERMINAL'] = terminal
                argv = self.run_launcher('space here', '$(touch unwanted)', '')['argv']
                self.assertEqual(argv[-4:], ['asciianimal', 'space here', '$(touch unwanted)', ''])
                self.assertIn(identity, argv)
                self.assertEqual(argv[0], terminal)

    def test_xdg_selection_preserves_profile_and_separator(self):
        terminal = self.stub('kitty')
        self.stub('xdg-terminal-exec', '''import sys
args = sys.argv[sys.argv.index('--') + 1:]
sys.stdout.buffer.write(b'kitty\\0--session\\0profile with spaces\\0--\\0')
sys.stdout.buffer.write(b''.join(a.encode() + b'\\0' for a in args))
''')
        self.env['TERMINAL'] = self.stub('other')
        argv = self.run_launcher('a b')['argv']
        self.assertEqual(argv[0], terminal)
        self.assertEqual(argv[-5:], ['--session', 'profile with spaces', '--', 'asciianimal', 'a b'])

    def test_kde_preference(self):
        self.stub('konsole')
        self.stub('kitty')
        self.stub('kreadconfig6', "print('kitty')\n")
        self.env['XDG_CURRENT_DESKTOP'] = 'KDE'
        self.assertEqual(Path(self.run_launcher()['argv'][0]).name, 'kitty')

    def test_kde_default_is_separate_konsole(self):
        self.stub('konsole')
        self.env['XDG_CURRENT_DESKTOP'] = 'KDE'
        result = self.run_launcher()
        self.assertIn('--separate', result['argv'])
        self.assertIn('asciianimal', result['argv'])

    def test_gnome_preference(self):
        self.stub('gsettings', '''print("'gnome-terminal'")\n''')
        self.stub('gnome-terminal')
        self.env['XDG_CURRENT_DESKTOP'] = 'GNOME'
        self.assertEqual(self.run_launcher()['argv'][-2:], ['--', 'asciianimal'])

    def test_failed_xdg_selection_uses_terminal_alternative(self):
        self.stub('xdg-terminal-exec', 'raise SystemExit(1)\n')
        self.stub('x-terminal-emulator')
        self.assertEqual(self.run_launcher()['argv'][-2:], ['-e', 'asciianimal'])

    def test_no_terminal(self):
        result = self.run_launcher(code=1)
        self.assertIn('no terminal found', result.stderr)

    def test_missing_explicit_terminal_does_not_change_preference(self):
        self.env['ASCIIANIMAL_TERMINAL'] = 'missing'
        self.stub('konsole')
        result = self.run_launcher(code=1)
        self.assertIn('terminal executable not found', result.stderr)

    def test_terminal_failure_is_returned_without_second_launch(self):
        self.env['ASCIIANIMAL_TERMINAL'] = self.stub('kitty', 'raise SystemExit(23)\n')
        self.run_launcher(code=23)


if __name__ == '__main__':
    unittest.main()
