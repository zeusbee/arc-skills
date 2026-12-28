import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest


INITIALIZER = Path(__file__).resolve().parents[1] / "scripts" / "init_go.py"


class GeneratedProjectTest(unittest.TestCase):
    def test_four_layers_and_entrypoint(self):
        module = "example.com/team/support/v2"
        with tempfile.TemporaryDirectory() as scratch:
            root = Path(scratch)
            project = root / "support"
            env = dict(os.environ, GOWORK="off", GOTOOLCHAIN="local", GOPROXY="off",
                       GOTELEMETRY="off", GOCACHE=str(root / "cache"))
            subprocess.run([sys.executable, str(INITIALIZER), str(project), "--module", module],
                           env=env, check=True)
            packages = subprocess.check_output(
                ["go", "list", "-f", '{{.ImportPath}} {{join .Imports " "}}', "./..."],
                cwd=project, env=env, text=True)
            prefix = module + "/"
            intake = "internal/intake/"
            graph = {}
            for line in packages.splitlines():
                name, *imports = line.split()
                graph[name[len(prefix):]] = {item[len(prefix):] for item in imports
                                             if item.startswith(prefix)}
            domain = intake + "domain"
            application = intake + "application"
            interface = intake + "interfaces/cli"
            memory = intake + "infrastructure/memory"
            self.assertEqual(graph[domain], set())
            self.assertEqual(graph[application], {domain})
            self.assertEqual(graph[interface], {application})
            self.assertEqual(graph[memory], {domain})
            self.assertTrue({interface, application, memory} <= graph["cmd/desk"])

            binary = root / "desk"
            subprocess.run(["go", "build", "-o", str(binary), "./cmd/desk"],
                           cwd=project, env=env, check=True)
            for args, code, stdout, error in [
                ([], 0, "case-42 claimed by agent-7\n", ""),
                (["case-42", "agent-8"], 0, "case-42 claimed by agent-8\n", ""),
                (["unknown", "agent-8"], 1, "", "ticket not found"),
                (["case-42"], 1, "", "usage: desk"),
            ]:
                with self.subTest(args=args):
                    result = subprocess.run([str(binary), *args], capture_output=True, text=True)
                    self.assertEqual((result.returncode, result.stdout), (code, stdout))
                    if code:
                        self.assertIn(error, result.stderr)
                    else:
                        self.assertEqual(result.stderr, "")


if __name__ == "__main__":
    unittest.main()
