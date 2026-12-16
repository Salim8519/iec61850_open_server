import assert from 'node:assert/strict';
import { readdirSync, readFileSync, statSync } from 'node:fs';
import { join } from 'node:path';
import test from 'node:test';
import { opensFile, OPEN_FILE_ACCEPT } from '../../frontend/src/state/projectFile.ts';

const SRC = new URL('../../frontend/src/', import.meta.url).pathname;
const read = (path: string) => readFileSync(join(SRC, path), 'utf8');
const sources = (folder: string): string[] => readdirSync(join(SRC, folder)).flatMap(name => {
  const path = join(folder, name);
  return statSync(join(SRC, path)).isDirectory() ? sources(path) : /\.tsx?$/.test(name) ? [path] : [];
});

test('a dropped file opens when File › Open would take it (ADR-0156)', () => {
  for (const name of ['Bay 1.CID', 'a.icd', 'station.scd', 'x.iid', 'North.scadabench', 'old.subsim']) {
    assert.ok(opensFile(name), name);
  }
  for (const name of ['notes.txt', 'model.xml', 'points.csv', 'scadabench']) assert.ok(!opensFile(name), name);
  assert.equal(OPEN_FILE_ACCEPT, '.cid,.icd,.scd,.iid,.scadabench');
});

test('every Browse button opens the engine window when there is one, else the browser chooser', () => {
  const chooser = read('ui/chooseFile.ts');
  assert.match(chooser, /if \(!engineWindows\(\)\) \{ input\.click\(\); return; \}/);
  assert.match(chooser, /input\.files = list\.files;\s*input\.dispatchEvent\(new Event\('change', \{ bubbles: true \}\)\)/);
  const opened = sources('.').filter(path => /type="file"/.test(read(path)));
  assert.ok(opened.length >= 9, `file inputs found: ${opened.length}`);
  for (const path of opened) {
    const text = read(path);
    assert.doesNotMatch(text, /\.current\?\.click\(\)/, `${path} opens the browser chooser directly`);
    assert.match(text, /chooseFile\(|onClick=\{labelChoose\}/, `${path} does not use the shared chooser`);
  }
});

test('the engine says whether it shows Windows windows; Python answers 404 and nothing changes', () => {
  const files = read('api/files.ts');
  assert.match(files, /fetch\('\/api\/v1\/files'/);
  assert.match(files, /if \(!response\.ok\) return null;/);
  assert.match(files, /response\.status === 204\) return \[\]/);
  assert.match(files, /form\.get\('names'\)/);
  assert.match(read('app/useEngineFiles.ts'), /loadFilePlaces\(\)/);
});

test('Save as uses the engine Save window first, then the browser one, then a download', () => {
  const saveAs = read('state/saveProjectAs.ts');
  const engine = saveAs.indexOf('if (engineWindows()) return saveProjectWithEngine(suggestedName);');
  assert.ok(engine > 0 && engine < saveAs.indexOf('showSaveFilePicker;'));
});

test('dropping files is handled by the app and never navigates away', () => {
  const drop = read('app/useFileDrop.ts');
  assert.match(drop, /event\.preventDefault\(\);\s*\/\/ a drop here is ours/);
  assert.match(drop, /files\.length > 1 \? FILE_COPY\.dropOne/);
  assert.match(drop, /!opensFile\(files\[0\]\.name\)/);
  const app = read('app/App.tsx');
  assert.match(app, /useFileDrop\(file => \{ void studio\.importFile\(file\); \}/);
  assert.match(app, /<FileWindowNote \/>/);
  assert.match(read('app/file-notes.css'), /pointer-events: none/);
});

test('Settings › About names the data folder when the engine gives it (ADR-0157)', () => {
  const settings = read('features/settings/SettingsPage.tsx');
  assert.match(settings, /loadFilePlaces\(\)\.then\(places => setDataFolder\(places\?\.data_folder \?\? ''\)\)/);
  assert.match(settings, /dataFolder \? \[\[FILE_COPY\.dataFolder, dataFolder\]/);
});
