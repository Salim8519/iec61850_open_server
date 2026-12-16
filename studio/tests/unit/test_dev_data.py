"""Development runs on the app's own data folder (ADR-0157) and hands Go's journal to Python."""
import sys
from pathlib import Path

STUDIO = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(STUDIO / "tools"))
import dev_data  # noqa: E402


def test_development_uses_the_apps_data_folder_on_windows():
    folder = dev_data.data_folder({"LOCALAPPDATA": r"C:\Users\me\AppData\Local"})
    assert folder == Path(r"C:\Users\me\AppData\Local") / "ScadaBench" / "data"
    assert dev_data.data_folder({}) == dev_data.OLD_DATA


def test_the_engine_is_told_to_adopt_the_old_development_folder():
    environment = dev_data.engine_environment({"LOCALAPPDATA": "L", "PATH": "p"})
    assert environment[dev_data.ADOPT_ENV] == str(dev_data.OLD_DATA) and environment["PATH"] == "p"
    assert dev_data.ADOPT_ENV not in dev_data.engine_environment({})


def test_fold_runs_only_when_there_is_something_to_hand_over(tmp_path, monkeypatch, capsys):
    old, shared = tmp_path / "old", tmp_path / "shared"
    old.mkdir()
    shared.mkdir()
    monkeypatch.setattr(dev_data, "OLD_DATA", old)
    dev_data.fold_for_python(shared, True)
    assert capsys.readouterr().out == ""
    (old / "autosave.scadabench").write_bytes(b"PK")
    dev_data.fold_for_python(shared, True)
    assert "--fold-journal" in capsys.readouterr().out
    (shared / "autosave.scadabench").write_bytes(b"PK")
    dev_data.fold_for_python(shared, True)
    assert capsys.readouterr().out == ""
    (shared / "autosave.journal").write_text("{}")
    dev_data.fold_for_python(shared, True)
    assert "--fold-journal" in capsys.readouterr().out


def test_both_launchers_use_it():
    for name in ("run_dev.py", "run_dev_engine.py"):
        text = (STUDIO / "tools" / name).read_text(encoding="utf-8")
        assert 'STUDIO / "data"' not in text and "dev_data.data_folder()" in text
    assert "dev_data.fold_for_python(data, False)" in (STUDIO / "tools/run_dev.py").read_text(encoding="utf-8")
