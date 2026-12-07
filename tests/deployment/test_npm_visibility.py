"""Exercise LoopAware's publication policy through the installed Gateway action."""

from __future__ import annotations

import importlib.util
import io
import json
import os
import shutil
import subprocess
import sys
import tarfile
from collections.abc import Callable
from dataclasses import dataclass
from datetime import datetime, timedelta, timezone
from pathlib import Path
from tempfile import TemporaryDirectory
from types import ModuleType
from unittest.mock import Mock

import pytest
import yaml
from ansible.parsing.dataloader import DataLoader
from ansible.playbook.play_context import PlayContext
from ansible.playbook.task import Task
from ansible.template import Templar


MANIFEST_PATH = Path(__file__).resolve().parents[2] / ".mprlab/deploy/resources.yml"
RESOURCE = "react-native-client"
VERIFY_OPERATION = "app_publish.npm.version_verify"
ARCHIVE_OPERATION = "app_publish.npm.archive_read"
CAPTURE_VARIABLE = "MPRLAB_LISTENER_EXECUTION_POLICY"


@dataclass(frozen=True)
class Gateway:
    """One installed runtime selected by the real controller invocation."""

    action_module: ModuleType
    ansible_root: Path
    executable: Path


class Clock:
    """Advance simulated time without a wall-clock wait."""

    def __init__(self) -> None:
        self.elapsed = 0.0

    def monotonic(self) -> float:
        return self.elapsed

    def sleep(self, seconds: float) -> None:
        self.elapsed += seconds


def prepare_synthetic_application(repository: Path, manifest: bytes) -> dict:
    """Write only declared synthetic inputs for an isolated selected application."""
    manifest_path = repository / ".mprlab/deploy/resources.yml"
    manifest_path.parent.mkdir(parents=True)
    manifest_path.write_bytes(manifest)
    selected_manifest = yaml.safe_load(manifest)["mprlab_resources"]
    environment_relative_path = selected_manifest["environment"]["source"]
    synthetic_environment = repository / environment_relative_path
    synthetic_environment.parent.mkdir(parents=True, exist_ok=True)
    synthetic_environment.write_text("".join(
        f'{name}="synthetic-policy-input"\n' for name in [entry["variable"] for entry in selected_manifest["environment"]["private_inputs"]]
    ))
    (repository / ".gitignore").write_text("/" + environment_relative_path + "\n")
    return selected_manifest


def fixture_environment(directory: Path, executable: Path) -> dict[str, str]:
    """Allow only tool search and fixture-owned process context into test children."""
    home = directory / "operator-home"
    temporary = directory / "temporary"
    home.mkdir(exist_ok=True)
    temporary.mkdir(exist_ok=True)
    return {
        "PATH": os.environ["PATH"],
        "HOME": str(home),
        "TMPDIR": str(temporary),
        "TMP": str(temporary),
        "TEMP": str(temporary),
        "LANG": "C",
        "CI": "1",
        "GIT_TERMINAL_PROMPT": "0",
        "GIT_CONFIG_NOSYSTEM": "1",
        "MPRLAB_GATEWAY_EXECUTABLE": str(executable),
    }


def controller_plan(executable: Path, directory: Path, manifest: bytes) -> subprocess.CompletedProcess[str]:
    """Plan a synced synthetic checkout through the installed Gateway toolchain."""
    directory = directory.resolve()
    repository = directory / "app"
    selected = prepare_synthetic_application(repository, manifest)
    # Exercise the whole declaration using actual tracked artifact inputs. The
    # synthetic environment remains isolated from the source checkout's inputs.
    artifacts = selected["artifacts"]
    paths = {artifact["source"] for artifact in artifacts.get("mobile", [])}
    paths.update(adapter for artifact in artifacts.get("mobile", [])
                 for adapter in artifact.get("build", {}).values())
    paths.update(artifact["source"] for artifact in artifacts.get("npm_packages", []))
    paths.update(artifact["source"]["path"] for artifact in artifacts.get("web_bundles", []))
    paths.update(artifact["build"]["dockerfile"] for artifact in artifacts.get("container_images", []))
    projects = selected["targets"]["docker_compose"]["projects"]
    paths.update(asset["source"] for project in projects for service in project["services"]
                 for asset in service.get("assets", []))
    archive = subprocess.run(
        ["git", "-C", str(MANIFEST_PATH.parents[2]), "archive", "HEAD", "--", *sorted(paths)],
        stdin=subprocess.DEVNULL, capture_output=True, timeout=30, check=True,
    )
    with tarfile.open(fileobj=io.BytesIO(archive.stdout)) as source:
        for member in source.getmembers():
            if member.isfile():
                destination = repository / member.name
                destination.parent.mkdir(parents=True, exist_ok=True)
                destination.write_bytes(source.extractfile(member).read())
    origin = directory / "origin.git"
    operator = directory / "operator"
    inventory = operator / "inventory/hosts.yml"
    inventory.parent.mkdir(parents=True)
    inventory.write_text("all:\n  hosts:\n    localhost:\n      ansible_connection: local\n")
    environment = fixture_environment(directory, executable)
    environment["GIT_ALLOW_PROTOCOL"] = "file"

    def git(*arguments: str) -> None:
        subprocess.run(
            ["git", "-C", str(repository), "-c", "core.hooksPath=/dev/null", *arguments],
            stdin=subprocess.DEVNULL, env=environment, capture_output=True, text=True, timeout=30, check=True,
        )

    git("init", "--bare", "-b", "master", str(origin))
    git("init", "-b", "master")
    git("add", ".gitignore", ".mprlab/deploy/resources.yml", *sorted(paths))
    git("-c", "user.name=Policy fixture", "-c", "user.email=fixture@example.invalid",
        "-c", "commit.gpgsign=false", "commit", "-m", "Publication policy fixture")
    git("remote", "add", "origin", str(origin))
    git("push", "-u", "origin", "master")
    canonical = "git@github.com:tyemirov/loopaware.git"
    git("remote", "set-url", "origin", canonical)
    git("config", f"url.{origin.as_uri()}.insteadOf", canonical)
    git("remote", "set-head", "origin", "master")

    # The installed planner opens a Unix socket. Keep its path within Darwin's socket limit.
    with TemporaryDirectory(prefix="loopaware-plan-", dir="/tmp") as temporary:
        environment["TMPDIR"] = temporary
        return subprocess.run(
            [str(executable), "app-plan-release", "--app-root", str(repository),
             "--operator-root", str(operator), "--ansible-inventory", str(inventory)],
            stdin=subprocess.DEVNULL,
            env=environment,
            capture_output=True,
            text=True,
            timeout=90,
            check=False,
        )


@pytest.fixture(scope="module")
def gateway(tmp_path_factory: pytest.TempPathFactory) -> Gateway:
    selected = shutil.which(os.environ["MPRLAB_GATEWAY_EXECUTABLE"])
    assert selected is not None, "The selected installed Gateway executable must be available on PATH"
    executable = Path(selected).resolve(strict=True)
    if executable.name == "mprlab-gateway-launcher":
        installation = (executable.parent / "active").resolve(strict=True)
        executable = installation / "runtime/bin/mprlab-gateway"
    ansible_root = executable.parents[1] / "deploy/ansible"
    directory = tmp_path_factory.mktemp("valid controller plan")
    validation = controller_plan(executable, directory, MANIFEST_PATH.read_bytes())
    assert validation.returncode == 0, validation.stdout + validation.stderr
    assert "PLAY RECAP" in validation.stdout and "changed=0" in validation.stdout
    spec = importlib.util.spec_from_file_location(
        "npm_visibility_action", ansible_root / "action_plugins/mprlab_network_operation.py"
    )
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return Gateway(module, ansible_root, executable)


def test_controller_rejects_unbounded_attempts(gateway: Gateway, tmp_path: Path) -> None:
    executable = gateway.executable
    document = yaml.safe_load(MANIFEST_PATH.read_text())
    operations = document["mprlab_resources"]["lifecycle"]["operations"]
    index = next(index for index, entry in enumerate(operations) if entry["name"] == VERIFY_OPERATION)
    operations[index]["polling"]["attempt_limit"] = 0
    validation = controller_plan(executable, tmp_path, yaml.safe_dump(document).encode())
    assert validation.returncode == 2
    assert f"/mprlab_resources/lifecycle/operations/{index}/polling/attempt_limit: invalid minimum" in validation.stderr
    assert "PLAY [" not in validation.stdout



@pytest.mark.parametrize("phase", ["release", "publish", "deploy"])
@pytest.mark.parametrize("scenario", ["conflicting-caller-values", "selected-file", "missing-selected-file"])
def test_lifecycle_make_environment(
    gateway: Gateway, tmp_path: Path, phase: str, scenario: str,
) -> None:
    """Resolve synthetic Make inputs through the installed SDK manifest boundary."""
    executable = gateway.executable
    repository = tmp_path / "application checkout"
    manifest = prepare_synthetic_application(repository, MANIFEST_PATH.read_bytes())
    shutil.copyfile(MANIFEST_PATH.parents[2] / "Makefile", repository / "Makefile")
    environment = fixture_environment(tmp_path, executable)
    environment["MPRLAB_GATEWAY_EXECUTABLE"] = sys.executable
    environment["FIXTURE_GATEWAY"] = str(executable)
    selected_file = repository / manifest["environment"]["source"]
    expected = {name: "synthetic-policy-input" for name in [entry["variable"] for entry in manifest["environment"]["private_inputs"]]}
    if scenario != "selected-file":
        environment.update(dict.fromkeys(expected, "synthetic-caller-input"))
    if scenario == "missing-selected-file":
        selected_file.unlink()

    other_file = repository / "configs/.env.loopaware"
    other_file.parent.mkdir()
    extra_read = tmp_path / "other-file-was-sourced"
    other_file.write_text("".join(f'{name}="synthetic-other-file"\n' for name in [entry["variable"] for entry in manifest["environment"]["private_inputs"]])
                          + f"printf unexpected > '{extra_read}'\n")
    receipt = tmp_path / "sdk-capture.json"
    child = ("import json,pathlib,os,sys; "
             "capture=json.loads(os.environ['MPRLAB_LISTENER_EXECUTION_POLICY']); "
             "envelope=json.loads(pathlib.Path(capture['path']).read_text()); "
             f"pathlib.Path({str(receipt)!r}).write_text(json.dumps("
             "{'inputs':envelope['inputs'],'stdin':sys.stdin.read()}))")
    # Replace only the lifecycle dispatch boundary; SDK manifest resolution stays real.
    (repository / phase).write_text(
        "import os,sys\n"
        f"assert sys.argv[1:] == ['--app-root', {str(repository)!r}]\n"
        "gateway=os.environ['FIXTURE_GATEWAY']\n"
        f"os.execve(gateway, [gateway, 'bootstrap-run', '--repo-root', {str(repository)!r}, "
        f"'--operation', 'app-{phase}', '--', sys.executable, '-c', {child!r}], os.environ)\n"
    )
    for arguments in (("init", "--quiet"), ("add", ".gitignore", ".mprlab/deploy/resources.yml", "Makefile")):
        subprocess.run(["git", "-C", str(repository), *arguments],
                       env=environment, stdin=subprocess.DEVNULL, capture_output=True, text=True, timeout=30, check=True)
    result = subprocess.run(["make", phase], cwd=repository, env=environment,
                            input="caller input must not reach Gateway\n", capture_output=True, text=True, timeout=30)
    assert not extra_read.exists(), "The lifecycle wrapper sourced an unselected environment file"
    if scenario == "missing-selected-file":
        assert result.returncode != 0
        assert manifest["environment"]["source"] in result.stderr
        assert not receipt.exists()
    else:
        assert result.returncode == 0, result.stdout + result.stderr
        observed = json.loads(receipt.read_text())
        assert observed["inputs"] == {
            "MPRLAB_PRIVATE_" + entry["id"].replace("-", "_").upper(): expected[entry["variable"]]
            for entry in manifest["environment"]["private_inputs"]
        }
        assert observed["stdin"] == ""


def run_manifest_envelope(repository: Path, directory: Path, ansible_root: Path, executable: Path) -> subprocess.CompletedProcess[str]:
    """Run the installed surface reader and envelope assertion through real Ansible."""
    lifecycle = yaml.safe_load((ansible_root / "playbooks/app-lifecycle-plan.yml").read_text())
    read_surface = next(task for task in lifecycle[0]["tasks"]
                        if task.get("name") == "Read selected application deployment surface")
    validation = yaml.safe_load((ansible_root / "playbooks/tasks/validate-selected-app-manifest.yml").read_text())
    envelope = next(task for task in validation
                    if task.get("name") == "Assert selected application manifest envelope")
    playbook = directory / "envelope.yml"
    playbook.write_text(yaml.safe_dump([{
        "hosts": "localhost", "connection": "local", "gather_facts": False,
        "vars": {
            "mprlab_application_root_raw": str(repository),
            "mprlab_application_manifest_relative_path": ".mprlab/deploy/resources.yml",
            "mprlab_selected_manifest_document": yaml.safe_load(MANIFEST_PATH.read_text()),
        },
        "tasks": [read_surface, envelope],
    }]))
    environment = fixture_environment(directory, executable)
    environment["ANSIBLE_NOCOLOR"] = "1"
    return subprocess.run(
        [str(executable.parents[2] / "toolchain/bin/ansible-playbook"), "-i", "localhost,", str(playbook)],
        env=environment, stdin=subprocess.DEVNULL, capture_output=True, text=True, timeout=30, check=False,
    )


def test_tracked_application_manifest_envelope(gateway: Gateway, tmp_path: Path) -> None:
    ansible_root = gateway.ansible_root
    executable = gateway.executable
    result = run_manifest_envelope(MANIFEST_PATH.parents[2], tmp_path, ansible_root, executable)
    assert result.returncode == 0, result.stdout + result.stderr


def test_manifest_envelope_rejects_extra_tracked_file(gateway: Gateway, tmp_path: Path) -> None:
    ansible_root = gateway.ansible_root
    executable = gateway.executable
    repository = tmp_path / "app"
    forbidden = repository / ".mprlab/deploy/tests/extra.txt"
    forbidden.parent.mkdir(parents=True)
    forbidden.write_text("Forbidden deployment surface fixture\n")
    manifest = repository / ".mprlab/deploy/resources.yml"
    manifest.write_bytes(MANIFEST_PATH.read_bytes())
    environment = fixture_environment(tmp_path, executable)
    for arguments in (("init",), ("add", ".mprlab/deploy")):
        subprocess.run(["git", "-C", str(repository), *arguments], env=environment,
                       stdin=subprocess.DEVNULL, capture_output=True, text=True, timeout=30, check=True)
    result = run_manifest_envelope(repository, tmp_path, ansible_root, executable)
    assert result.returncode == 2, result.stdout + result.stderr
    assert "app_lifecycle.invalid_manifest: selected application must track the single manifest" in result.stdout


def synthetic_capture(gateway: Gateway, tmp_path: Path, ambient: dict[str, str] | None = None) -> dict:
    action_module = gateway.action_module
    executable = gateway.executable
    repository = tmp_path / "application"
    manifest = prepare_synthetic_application(repository, MANIFEST_PATH.read_bytes())
    environment = fixture_environment(tmp_path, executable)
    if ambient:
        environment.update(ambient)
    child = """import json,os,pathlib
capture=json.loads(os.environ['MPRLAB_LISTENER_EXECUTION_POLICY'])
envelope=json.loads(pathlib.Path(capture['path']).read_text())
print(json.dumps({'descriptor':capture,'envelope':envelope}))
"""
    result = subprocess.run(
        [str(executable), "bootstrap-run", "--repo-root", str(repository.resolve()),
         "--operation", "app-publish", "--", sys.executable, "-c", child],
        env=environment, stdin=subprocess.DEVNULL, capture_output=True, text=True, timeout=30, check=False,
    )
    assert result.returncode == 0, result.stderr
    if ambient:
        assert all(value not in result.stdout for value in ambient.values()), "Ambient values entered the policy capture"
    captured = json.loads(result.stdout)
    envelope = captured["envelope"]
    assert envelope["inputs"] == {"MPRLAB_PRIVATE_" + entry["id"].replace("-", "_").upper(): "synthetic-policy-input" for entry in manifest["environment"]["private_inputs"]}
    assert all(value == "synthetic-policy-input" for inputs in envelope["host_inputs"].values()
               for value in inputs.values())
    capture_path = tmp_path / "mprlab-captured-manifest-test.json"
    capture_path.write_text(json.dumps(envelope))
    descriptor = captured["descriptor"]
    descriptor["path"] = str(capture_path)
    return json.loads(action_module._contract.mprlab_resource_capture(
        json.dumps(descriptor), "publication/" + RESOURCE + "/publish", "app-publish",
    ))


@pytest.fixture
def capture(gateway: Gateway, tmp_path: Path) -> dict:
    return synthetic_capture(gateway, tmp_path)


def test_bootstrap_capture_uses_manifest_inputs_with_ambient_values(gateway: Gateway, tmp_path: Path) -> None:
    names = (
        "NPM_API_KEY", "GH_TOKEN", "GITHUB_TOKEN", "NODE_AUTH_TOKEN",
        "MPRLAB_CAPTURED_INPUT_ROOT", "MPRLAB_LISTENER_EXECUTION_POLICY",
        "MPRLAB_TAUTH_MANAGEMENT_URL", "MPRLAB_TAUTH_PROVISIONING_CREDENTIALS",
        "UNDECLARED_APPLICATION_SECRET",
    )
    synthetic_capture(gateway, tmp_path, dict.fromkeys(names, "synthetic-ambient-context-must-not-enter-capture"))


@pytest.mark.parametrize(("operation", "minutes"), [("app-release", 30), ("app-publish", 240), ("app-deploy", 330)])
def test_lifecycle_phase_completion_budget(
    gateway: Gateway, tmp_path: Path, operation: str, minutes: int,
) -> None:
    """Resolve each phase's own completion budget through the Gateway policy capture."""
    executable = gateway.executable
    repository = tmp_path / "application"
    prepare_synthetic_application(repository, MANIFEST_PATH.read_bytes())
    environment = fixture_environment(tmp_path, executable)
    for arguments in (("init", "--quiet"), ("add", ".gitignore", ".mprlab/deploy/resources.yml")):
        subprocess.run(["git", "-C", str(repository), *arguments],
                       env=environment, stdin=subprocess.DEVNULL, capture_output=True,
                       text=True, timeout=30, check=True)
    child = f"import json, os; print(json.loads(os.environ[{CAPTURE_VARIABLE!r}])['parent_deadline'])"
    budget = timedelta(minutes=minutes)
    before = datetime.now(timezone.utc)
    result = subprocess.run(
        [str(executable), "bootstrap-run", "--repo-root", str(repository.resolve()),
         "--operation", operation, "--", sys.executable, "-c", child],
        env=environment, stdin=subprocess.DEVNULL,
        capture_output=True, text=True, timeout=30, check=False,
    )
    after = datetime.now(timezone.utc)
    assert result.returncode == 0, result.stdout + result.stderr
    deadline = datetime.fromisoformat(result.stdout.strip())
    assert before + budget <= deadline <= after + budget


@pytest.fixture
def observe(gateway: Gateway, capture: dict, monkeypatch: pytest.MonkeyPatch) -> Callable:
    action_module = gateway.action_module
    executable = gateway.executable
    manifest = action_module._contract.mprlab_captured_manifest(json.dumps(capture))["mprlab_resources"]
    publication = next(entry for entry in manifest["publications"]["npm"]["packages"] if entry["id"] == RESOURCE)
    artifact = next(entry for entry in manifest["artifacts"]["npm_packages"] if entry["id"] == publication["artifact"])

    def run(*, ready_after: float = 78, error: str = "E404", operation: str = VERIFY_OPERATION,
            parent_seconds: float | None = None) -> tuple[dict, Clock, list[float]]:
        request = {
            "schema_version": 1,
            "action": "read-version",
            "application_root": "/synthetic/application",
            "owner": manifest["owner"],
            "registry": publication["registry"],
            "package": artifact["package"],
            "version": "0.0.0-test",
        }
        if operation == ARCHIVE_OPERATION:
            request.update(action="compare", archive="/synthetic/archive/package.tgz")
            response = {"package": request["package"], "version": request["version"], "status": "verified"}
        else:
            response = [{"name": request["package"], "version": request["version"]}]
        arguments = {"argv": [str(executable), "npm-publication-operation"], "stdin": json.dumps(request)}
        descriptor = capture.copy()
        if parent_seconds is not None:
            descriptor["parent_deadline"] = (datetime.now(timezone.utc) + timedelta(seconds=parent_seconds)).isoformat()
        monkeypatch.setenv(CAPTURE_VARIABLE, json.dumps(descriptor))
        clock = Clock()
        calls = []

        def provider(*, module_name: str, module_args: dict, **_: object) -> dict:
            assert module_name == "ansible.builtin.command"
            assert module_args == arguments
            calls.append(clock.monotonic())
            if clock.monotonic() < ready_after:
                return {"rc": 1, "failed": True, "stderr": "npm error code " + error}
            return {"rc": 0, "stdout": json.dumps(response)}

        loader = DataLoader()
        task = Task.load({"action": "mprlab_network_operation", "args": {
            "operation": operation, "classification": "retry_safe", "module": "ansible.builtin.command",
            "module_args": arguments,
        }}, loader=loader)
        connection = Mock()
        connection._shell.tmpdir = None
        action = action_module.ActionModule(task, connection, PlayContext(), loader, Templar(loader=loader), Mock(), clock=clock)
        monkeypatch.setattr(action, "_execute_module", provider)
        result = action.run(task_vars={})
        return result, clock, calls

    return run


def test_accepted_version_becomes_readable_after_processing(observe: Callable) -> None:
    result, _, calls = observe()
    assert result["rc"] == 0, result
    assert len(calls) > 4
    assert 78 <= calls[-1] < 88


def test_absent_version_stops_at_publication_deadline(observe: Callable) -> None:
    result, clock, calls = observe(ready_after=float("inf"))
    assert result["failed"]
    assert "deadline_exhausted" in result.get("msg", ""), result
    assert 4 * 60 * 60 - 10 <= clock.elapsed < 4 * 60 * 60
    assert calls[-1] == clock.elapsed


def test_parent_deadline_stops_observation_earlier(observe: Callable) -> None:
    result, clock, calls = observe(parent_seconds=20)
    assert result["failed"]
    assert "deadline_exhausted" in result.get("msg", ""), result
    assert clock.elapsed < 20
    assert calls[-1] == clock.elapsed


@pytest.mark.parametrize("error", ["E401", "E403"])
def test_authentication_errors_stop_immediately(observe: Callable, error: str) -> None:
    result, clock, calls = observe(error=error)
    assert result["rc"] == 1
    assert error in result["stderr"]
    assert calls == [0]
    assert clock.elapsed == 0


def test_initial_version_read_keeps_the_existing_attempt_limit(observe: Callable) -> None:
    result, _, calls = observe(operation="app_publish.npm.version_read", error="connection reset")
    assert result["rc"] == 1
    assert len(calls) == 4


def test_publish_mutation_keeps_the_existing_retry_policy(gateway: Gateway, capture: dict) -> None:
    action_module = gateway.action_module
    contract = action_module._contract
    policy = contract.mprlab_execution_policy(json.dumps(capture), "app_publish.npm.publish")
    plan = action_module._retry.compile_plan(contract.mprlab_execution_polling(policy))
    assert [entry["delay_seconds"] for entry in plan.entries(limit=5)] == [0, 2, 5, 10]



def test_archive_policy_matches_version_visibility_without_new_deadlines(
    gateway: Gateway, capture: dict,
) -> None:
    action_module = gateway.action_module
    contract = action_module._contract
    archive = contract.mprlab_execution_policy(json.dumps(capture), ARCHIVE_OPERATION)
    version = contract.mprlab_execution_policy(json.dumps(capture), VERIFY_OPERATION)
    publish = contract.mprlab_execution_policy(json.dumps(capture), "app_publish.npm.publish")
    assert contract.mprlab_execution_polling(archive) == contract.mprlab_execution_polling(version)
    assert contract.mprlab_execution_polling(archive)["attempt_limit"] == 1443
    for timeout in ("startup", "completion", "readiness", "request", "shutdown"):
        assert archive[timeout] == publish[timeout]
    assert archive["completion"] == 4 * 60 * 60 * 1_000_000_000


def test_archive_transport_recovers_after_four_attempts(observe: Callable) -> None:
    result, _, calls = observe(operation=ARCHIVE_OPERATION, error="connection reset")
    assert result["rc"] == 0, result
    assert len(calls) > 4
    assert 78 <= calls[-1] < 88


def test_archive_transport_exhausts_at_existing_publication_deadline(observe: Callable) -> None:
    result, clock, calls = observe(operation=ARCHIVE_OPERATION, error="connection reset", ready_after=float("inf"))
    assert result["failed"]
    assert "deadline_exhausted" in result.get("msg", ""), result
    assert len(calls) <= 1443
    assert 4 * 60 * 60 - 10 <= clock.elapsed < 4 * 60 * 60


def test_archive_transport_respects_shorter_parent_deadline(observe: Callable) -> None:
    result, clock, calls = observe(operation=ARCHIVE_OPERATION, error="connection reset", parent_seconds=20)
    assert result["failed"]
    assert "deadline_exhausted" in result.get("msg", ""), result
    assert clock.elapsed < 20
    assert calls[-1] == clock.elapsed


@pytest.mark.parametrize("error", ["E401", "E403"])
def test_archive_authentication_errors_stop_immediately(observe: Callable, error: str) -> None:
    result, clock, calls = observe(operation=ARCHIVE_OPERATION, error=error)
    assert result["rc"] == 1
    assert error in result["stderr"]
    assert calls == [0]
    assert clock.elapsed == 0


def test_archive_etarget_recovers_after_four_attempts(observe: Callable) -> None:
    result, _, calls = observe(operation=ARCHIVE_OPERATION, error="ETARGET")
    assert result["rc"] == 0, result
    assert len(calls) > 4
    assert 78 <= calls[-1] < 88


def test_archive_etarget_exhausts_at_existing_publication_deadline(observe: Callable) -> None:
    result, clock, calls = observe(operation=ARCHIVE_OPERATION, error="ETARGET", ready_after=float("inf"))
    assert result["failed"]
    assert "deadline_exhausted" in result.get("msg", ""), result
    assert 4 < len(calls) <= 1443
    assert 4 * 60 * 60 - 10 <= clock.elapsed < 4 * 60 * 60
    assert calls[-1] == clock.elapsed


def test_archive_etarget_respects_shorter_parent_deadline(observe: Callable) -> None:
    result, clock, calls = observe(operation=ARCHIVE_OPERATION, error="ETARGET", parent_seconds=20)
    assert result["failed"]
    assert "deadline_exhausted" in result.get("msg", ""), result
    assert 1 < len(calls) <= 4
    assert clock.elapsed < 20
    assert calls[-1] == clock.elapsed
