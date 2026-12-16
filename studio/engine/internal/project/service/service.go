// Package service is ProjectService (projects/service.py) for the Go engine: it composes
// the SCL importer, the pure project rules and the store. Mutations are serialised by one
// mutation lock (the project actor) and publish a new immutable state by atomic pointer;
// readers never wait. Every committed change is journaled and fsynced before the call
// returns (Python saved synchronously) and a coalesced background snapshot rewrites
// autosave.scadabench. Project trees are copy-on-write: published objects are never mutated.
package service

import (
	"sync"
	"sync/atomic"
	"time"

	"studio-engine/internal/apperr"
	"studio-engine/internal/project"
	"studio-engine/internal/project/history"
	"studio-engine/internal/pyjson"
	"studio-engine/internal/scl"
	"studio-engine/internal/store/archive"
	"studio-engine/internal/store/autosave"
	"studio-engine/internal/store/modelcache"
)

// SnapshotInterval is the minimum time between two background autosave snapshots: every
// edit is durable in the journal at once; a burst of canvas edits costs one snapshot per
// interval instead of one per edit. Save, Close and Flush never wait for it.
const SnapshotInterval = time.Second

// Config wires the service to its data folder and collaborators.
type Config struct {
	DataDir  string
	Importer *scl.Importer
	// OnChange is ProjectService.on_change(revision, source): source is nil, a tab id or
	// "gateway". The event layer turns it into project_changed.
	OnChange func(revision int64, source any)
	// OnSnapshotError receives background autosave failures (logged; the journal keeps the
	// change durable).
	OnSnapshotError func(error)
	NewID           func() string
	// ModelCache, when set, keeps derived IED models so reopening skips the SCL rebuild.
	ModelCache *modelcache.Cache
}

type state struct {
	project  *pyjson.Object
	compact  *pyjson.Object
	notice   *pyjson.Object
	revision int64
}

// Service owns the engineering project.
type Service struct {
	config    Config
	sessionID string
	encoder   *archive.Encoder
	journal   *autosave.Journal
	snapshots *autosave.SnapshotWriter
	mutate    sync.Mutex
	seq       uint64 // journal and snapshot sequence (Python's revision does not move on every save)
	current   atomic.Pointer[state]
	compactor *project.Compactor // compact documents with cached SCL digests (save path)
	index     *project.Index     // ref maps of the IED lists for diagram re-validation
	validated *pyjson.Object     // the last diagram this service validated (mutate held)
	// validatedIEDs is the IED list validated was checked against.
	validatedIEDs []any
	history       *history.History // Undo/Redo steps (mutate held; ADR-0135)
	replaying     bool             // the commit in progress is not an Undo step (mutate held)
	replacing     bool             // the commit in progress replaces the project: open, new, close (mutate held)
	running       atomic.Bool      // IEDs run: changes are not steps, Undo is refused
	recovered     atomic.Value     // id (string) of the project startup recovery opened
	manual        atomic.Bool      // auto save is off: commits are not written (manual_save.go)
	unsaved       atomic.Bool      // auto save off and changes Save has not written
}

// New creates the service with a new empty project. Fold the journal of an earlier run
// (autosave.Fold) before calling New; startup recovery then restores the autosave.
func New(config Config) (*Service, error) {
	if config.NewID == nil {
		config.NewID = scl.RandomID
	}
	if config.OnChange == nil {
		config.OnChange = func(int64, any) {}
	}
	s := &Service{config: config, sessionID: config.NewID(), encoder: archive.NewEncoder(),
		compactor: project.NewCompactor(), index: project.NewIndex(), history: history.New(undoRules{}, time.Now)}
	journal, err := autosave.OpenJournal(config.DataDir, s.encoder)
	if err != nil {
		return nil, err
	}
	s.journal = journal
	onError := func(uint64, error) {}
	if config.OnSnapshotError != nil {
		onError = func(_ uint64, err error) { config.OnSnapshotError(err) }
	}
	s.snapshots = autosave.NewSnapshotWriter(config.DataDir, s.encoder, journal, onError)
	s.snapshots.SetInterval(SnapshotInterval)
	fresh := project.NewProject(config.NewID())
	s.current.Store(&state{project: fresh, compact: project.Compact(fresh)})
	return s, nil
}

// Close writes the last snapshot and removes the journal (process exit).
func (s *Service) Close() error { return s.snapshots.Close() }

// Revision is the in-memory revision counter.
func (s *Service) Revision() int64 { return s.current.Load().revision }

// SessionID is the per-process session id of the snapshot API.
func (s *Service) SessionID() string { return s.sessionID }

// Importer is the SCL importer (schema validator and id source) the service imports with.
func (s *Service) Importer() *scl.Importer { return s.config.Importer }

// Project returns the current project tree (immutable; do not modify).
func (s *Service) Project() *pyjson.Object { return s.current.Load().project }

// State is the project tree and its revision, read together (what Python read under
// service.lock).
func (s *Service) State() (*pyjson.Object, int64) {
	st := s.current.Load()
	return st.project, st.revision
}

// Snapshot is ProjectService.snapshot().
func (s *Service) Snapshot() *pyjson.Object {
	st := s.current.Load()
	return project.Snapshot(st.project, st.notice, s.sessionID, st.revision)
}

// Export is ProjectService.export(): the archive bytes of the current project.
func (s *Service) Export() ([]byte, error) {
	return s.encoder.Encode(s.current.Load().compact)
}

// Save is ProjectService.save(): the current project written to autosave.scadabench now
// (with auto save off, the only way changes reach it).
func (s *Service) Save() error {
	st := s.current.Load()
	if _, err := s.encoder.Encode(st.compact); err != nil {
		return err
	}
	s.mutate.Lock()
	st = s.current.Load() // the latest change, so Unsaved is only cleared for what was written
	s.seq++
	saved := s.seq
	s.snapshots.Request(saved, st.compact)
	s.mutate.Unlock()
	if err := s.snapshots.Flush(); err != nil {
		return saveFailed(err)
	}
	s.mutate.Lock()
	if s.seq == saved {
		s.unsaved.Store(false)
	}
	s.mutate.Unlock()
	return nil
}

// commit persists next (journal line + coalesced snapshot) and publishes it; bump says
// whether ProjectService.changed() runs (revision + on_change). Called with mutate held.
func (s *Service) commit(next *pyjson.Object, notice *pyjson.Object, bump bool, source any) error {
	prev := s.current.Load()
	compactNext := s.compactor.Compact(next)
	_, size, err := s.encoder.Checksum(compactNext)
	if err != nil {
		return err
	}
	if size > archive.MaxUnpacked {
		return apperr.New("Engineering project exceeds the 1 GB save limit; nothing was written")
	}
	revision := prev.revision
	if bump {
		revision++
	}
	s.seq++
	if err := s.persist(prev.compact, compactNext); err != nil {
		return err
	}
	s.current.Store(&state{project: next, compact: compactNext, notice: notice, revision: revision})
	if bump && !s.replaying && !s.running.Load() {
		s.history.Record(prev.project, next, source)
	}
	if bump {
		s.config.OnChange(revision, source)
	}
	return nil
}
