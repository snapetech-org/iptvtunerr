import re
import unittest
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
CI_WORKFLOW = (ROOT / ".github/workflows/ci.yml").read_text(encoding="utf-8")


def job_block(name: str) -> str:
    match = re.search(
        rf"(?ms)^  {re.escape(name)}:\n(.*?)(?=^  [A-Za-z0-9_-]+:\n|\Z)",
        CI_WORKFLOW,
    )
    if match is None:
        raise AssertionError(f"CI workflow is missing the {name!r} job")
    return match.group(1)


class CIRunnerRoutingTests(unittest.TestCase):
    def test_trusted_verification_jobs_use_hosted_linux_runners(self):
        for name in ("verify", "smoke"):
            with self.subTest(job=name):
                block = job_block(name)
                self.assertIn("runs-on: ubuntu-latest", block)
                self.assertNotIn("self-hosted", block)

    def test_package_asset_contract_uses_hosted_linux_runner(self):
        block = job_block("release-assets")
        self.assertIn("runs-on: ubuntu-latest", block)
        self.assertNotIn("self-hosted", block)
        self.assertIn(
            "bash scripts/install-ci-tools.sh rpm zip debian-packaging", block
        )

    def test_windows_jobs_keep_native_windows_runner(self):
        workflow = (ROOT / ".github/workflows/windows-smoke.yml").read_text(encoding="utf-8")
        self.assertIn("runs-on: windows-latest", workflow)


if __name__ == "__main__":
    unittest.main()
