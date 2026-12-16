"""The data folder development runs on, made ready for the engine that starts (ADR-0157).

Development uses the app's own data folder, %LOCALAPPDATA%\\ScadaBench\\data, like the
installed and the portable ScadaBench, so the project open in development is the project the
app opens. Without LOCALAPPDATA (not Windows) it stays studio/data. studio/data, the folder
development used before, is adopted once by the Go engine (SCADABENCH_ADOPT_DATA) while the
shared folder has no project. Before the Python engine starts, the Go engine folds the
journal a Go run left behind (studio_server --fold-journal), whichever launcher started it,
so Python opens exactly what Go saved.
"""
from pathlib import Path
import os
import subprocess
import sys

TOOLS = Path(__file__).resolve().parent
STUDIO = TOOLS.parent
ENGINE = STUDIO / "engine"
SERVER = STUDIO / "build/engine/studio_server.exe"
OLD_DATA = STUDIO / "data"
ADOPT_ENV = "SCADABENCH_ADOPT_DATA"  # datafolder.AdoptEnv
WORK = ("autosave.scadabench", "autosave.subsim", "autosave.journal")  # datafolder workNames

sys.path.insert(0, str(TOOLS))
from build_goose_engine import go_command  # noqa: E402


def data_folder(environ=None):
    local = (os.environ if environ is None else environ).get("LOCALAPPDATA", "")
    return Path(local) / "ScadaBench" / "data" if local else OLD_DATA


def engine_environment(environ=None):
    """The engines' environment: it names studio/data for the Go engine to adopt."""
    environment = dict(os.environ if environ is None else environ)
    if data_folder(environment) != OLD_DATA:
        environment[ADOPT_ENV] = str(OLD_DATA)
    return environment


def has_work(folder):
    return any((folder / name).exists() for name in WORK)


def build_server():
    environment = {**os.environ, "CGO_ENABLED": "0", "GOOS": "windows", "GOARCH": "amd64"}
    SERVER.parent.mkdir(parents=True, exist_ok=True)
    completed = subprocess.run([go_command(), "build", "-o", str(SERVER), "./cmd/studio_server"],
                               cwd=ENGINE, env=environment)
    if completed.returncode:
        raise SystemExit(f"Building the Go engine failed with exit code {completed.returncode}.")


def fold_for_python(data, print_only, environ=None):
    """Python reads only autosave.scadabench: the Go engine adopts studio/data when the shared
    folder has no project yet and folds a leftover journal into the autosave."""
    adopt = data != OLD_DATA and not has_work(data) and has_work(OLD_DATA)
    if not (data / "autosave.journal").exists() and not adopt:
        return
    if print_only:
        print(SERVER, "--fold-journal", data)
        return
    build_server()
    completed = subprocess.run([str(SERVER), "--fold-journal", str(data)], env=engine_environment(environ))
    if completed.returncode:
        raise SystemExit("The Go engine's saved changes could not be handed to the Python engine; "
                         "both files were kept. Close any running ScadaBench, start with --engine go, "
                         "or inspect the data folder.")
