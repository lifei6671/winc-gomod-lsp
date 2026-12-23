package lsp

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"os"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/lifei6671/winc-gomod-lsp/internal/document"
	"github.com/lifei6671/winc-gomod-lsp/internal/modfile"
	"github.com/lifei6671/winc-gomod-lsp/internal/update"
	"github.com/sourcegraph/jsonrpc2"
)

const Version = "0.1.1"

type object = map[string]any

type openDocument struct {
	mode       displayMode
	indirect   bool
	published  bool
	notes      map[int]string
	hover      *hoverRequest
	snapshot   document.Snapshot
	parsed     *modfile.File
	change     *edit
	ready      bool
	timer      *time.Timer
	cancel     context.CancelFunc
	checking   bool
	standalone bool
	markdown   bool
	report     update.Report
	upgraded   string // dependency to mark until the next save or edit
}

type server struct {
	generation          uint64
	mu                  sync.Mutex
	docs                map[string]*openDocument
	roots               []string
	encoding            string
	refresh, apply      bool
	workDone            bool
	goMissingNotified   bool
	markdown            bool
	progressID          atomic.Uint64
	progressTasks       sync.WaitGroup
	shutdown, exited    bool
	trace               bool
	dir                 string
	pending             *pendingEdit
	upgrades            map[string]*upgrade
	pairSent            bool
	checker             *update.Checker
	workers             sync.WaitGroup
	refreshTimer        *time.Timer
	auto                bool
	mode                displayMode
	indirect, changelog bool
}

func configuredInterval() time.Duration {
	interval, err := time.ParseDuration(os.Getenv("GOMOD_LSP_CHECK_INTERVAL"))
	if err != nil || interval < time.Minute || interval > 24*time.Hour {
		return update.DefaultInterval
	}
	return interval
}

func Serve(in io.ReadCloser, out io.Writer, indirect bool) int {
	return serve(in, out, indirect, configuredInterval())
}

func serve(in io.ReadCloser, out io.Writer, indirect bool, interval time.Duration) int {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := &server{
		docs: make(map[string]*openDocument), trace: os.Getenv("GOMOD_LSP_TRACE") == "1",
		dir: os.Getenv("GOMOD_LSP_P0_DIR"),
		checker: update.New(update.Policy{
			Interval: interval, Indirect: indirect, Prerelease: os.Getenv("GOMOD_LSP_PRERELEASE"),
		}),
		mode: configuredMode(), indirect: indirect, changelog: os.Getenv("GOMOD_LSP_CHANGELOG") != "false",
		auto: os.Getenv("GOMOD_LSP_AUTO_CHECK") != "false",
	}
	c := jsonrpc2.NewConn(ctx, jsonrpc2.NewBufferedStream(stdio{in, out}, codec{}), s)
	<-c.DisconnectNotify()
	s.mu.Lock()
	code := 1
	if s.exited && s.shutdown {
		code = 0
	}
	s.stop()
	s.mu.Unlock()
	s.workers.Wait()
	s.progressTasks.Wait()
	s.checker.Wait()
	return code
}

func (s *server) stop() {
	s.shutdown = true
	if s.refreshTimer != nil {
		s.refreshTimer.Stop()
	}
	if s.pending != nil {
		s.pending.cancel()
	}
	for _, u := range s.upgrades {
		u.cancel()
	}
	for uri := range s.docs {
		s.drop(uri)
	}
}

func (s *server) debug(format string, args ...any) {
	if s.trace {
		log.Printf(format, args...)
	}
}

type initializeParams struct {
	ClientInfo       struct{ Name, Version string }
	RootURI          string
	WorkspaceFolders []struct{ URI string }
	Capabilities     struct {
		TextDocument struct {
			Hover struct{ ContentFormat []string }
		}
		General   struct{ PositionEncodings []string }
		Window    struct{ WorkDoneProgress bool }
		Workspace struct {
			InlayHint     struct{ RefreshSupport bool }
			ApplyEdit     bool
			WorkspaceEdit struct{ DocumentChanges bool }
		}
	}
}

// Stock clients reuse document versions across close/open. Allow only the
// specific build and architecture that passed the two-buffer tests.
func verifiedClient(goos, arch, name, version string) bool {
	return goos == "windows" && arch == "amd64" && name == "Winc" && version == "0.3.798-p4.1"
}

func (s *server) initialize(p initializeParams) object {
	for _, folder := range p.WorkspaceFolders {
		s.roots = append(s.roots, folder.URI)
	}
	if len(s.roots) == 0 && p.RootURI != "" {
		s.roots = []string{p.RootURI}
	}
	caps := p.Capabilities
	s.encoding = document.UTF16
	for _, v := range caps.General.PositionEncodings {
		if v == document.UTF32 || v == document.UTF16 {
			s.encoding = v
			break
		}
	}
	s.refresh = caps.Workspace.InlayHint.RefreshSupport
	s.workDone = caps.Window.WorkDoneProgress
	for _, kind := range caps.TextDocument.Hover.ContentFormat {
		if kind == "markdown" || kind == "plaintext" {
			s.markdown = kind == "markdown"
			break
		}
	}
	s.apply = caps.Workspace.ApplyEdit && caps.Workspace.WorkspaceEdit.DocumentChanges
	s.debug("initialize encoding=%s refresh=%t apply=%t", s.encoding, s.refresh, s.apply)
	result := object{
		"positionEncoding":  s.encoding,
		"textDocumentSync":  object{"openClose": true, "change": 1, "save": true},
		"inlayHintProvider": true,
		"hoverProvider":     true,
		"semanticTokensProvider": object{
			"legend": object{"tokenTypes": semanticTypes, "tokenModifiers": []string{}},
			"full":   true,
		},
	}
	commands := []string{refreshCommand, displayCommand}
	if s.apply {
		commands = append(commands, probeCommand)
		if verifiedClient(runtime.GOOS, runtime.GOARCH, p.ClientInfo.Name, p.ClientInfo.Version) {
			s.upgrades = make(map[string]*upgrade)
			commands = append(commands, upgradeCommand)
		}
	}
	result["codeActionProvider"] = true
	result["executeCommandProvider"] = object{"commands": commands}
	return object{"capabilities": result, "serverInfo": object{"name": "gomod-lsp", "version": Version}}
}

type params struct {
	Text         *string
	TextDocument struct {
		URI     string
		Version *int32
		Text    string
	}
	ContentChanges []struct {
		Range *span
		Text  string
	}
	Range     span
	Position  position
	Context   struct{ Only []string }
	ID        jsonrpc2.ID
	Command   string
	Arguments []target
}

func (s *server) drop(uri string) {
	if d := s.docs[uri]; d != nil {
		d.cancelHover()
		if d.cancel != nil {
			d.cancel()
		}
		if d.timer != nil {
			d.timer.Stop()
		}
		delete(s.docs, uri)
	}
}

// A failed parse or invalid save won't produce a later query result.
// Ask the client to discard any rendered edits when invalidating the snapshot.
func (s *server) invalidate(ctx context.Context, c *jsonrpc2.Conn, uri string) {
	if old := s.docs[uri]; old != nil {
		old.clearDiagnostics(ctx, c)
		if len(old.report.Results) != 0 || old.upgraded != "" {
			s.queueRefresh(ctx, c)
		}
	}
	s.drop(uri)
}

func (s *server) sync(ctx context.Context, c *jsonrpc2.Conn, method string, p params) {
	td := p.TextDocument
	uri := td.URI
	old := s.docs[uri]
	// Winc may reuse the same URI and version across close/open. A successful
	// response cannot establish which buffer received an in-flight request.
	if edit := s.pending; edit != nil && (method == "textDocument/didClose" || method == "textDocument/didOpen") &&
		uri != "" && (uri == edit.modURI || uri == edit.sumURI) {
		edit.closed = true
	}
	if method == "textDocument/didClose" {
		if old != nil {
			old.clearDiagnostics(ctx, c)
		}
		s.drop(uri)
		return
	}
	var file document.File
	if method == "textDocument/didChange" {
		if old == nil || (td.Version != nil && *td.Version <= old.snapshot.Version) {
			return
		}
		file = old.snapshot.File
		// Full sync: a later full replacement supersedes all earlier content.
		if n := len(p.ContentChanges); n == 0 || p.ContentChanges[n-1].Range != nil {
			if file.IsSum {
				s.invalidate(ctx, c, uri)
				return
			}
			td.Text = ""
		} else {
			td.Text = p.ContentChanges[n-1].Text
		}
	} else {
		if method == "textDocument/didSave" {
			if old == nil {
				return
			}
			td.Version = &old.snapshot.Version
			// didSave is unversioned. Only didChange may replace editor text.
			td.Text = old.snapshot.Text()
		}
		var err error
		file, err = document.Resolve(uri, s.roots)
		if err != nil {
			s.invalidate(ctx, c, uri)
			s.debug("%s ignored: invalid module file", method)
			return
		}
	}
	s.invalidate(ctx, c, uri)
	if td.Version == nil {
		return
	}
	s.generation++
	snapshot, err := file.Snapshot(td.Text, *td.Version, s.generation, s.encoding)
	if err != nil {
		return
	}
	d := &openDocument{snapshot: snapshot, markdown: s.markdown, standalone: file.WorkFile != "" || file.WorkErr != nil, mode: s.mode, indirect: s.indirect}
	// go.sum participates only in conflict detection. Never parse or query it.
	if file.IsSum {
		if method != "textDocument/didSave" || p.Text == nil || *p.Text == td.Text {
			s.docs[uri] = d
		}
		return
	}
	s.docs[uri] = d
	if method == "textDocument/didSave" && (old.parsed == nil || (p.Text != nil && *p.Text != td.Text)) {
		// An unversioned save cannot restore edits after a mismatch or parse failure.
		s.debug("didSave version=%d waiting for full sync", snapshot.Version)
		return
	}
	d.parsed, err = modfile.Parse(snapshot.Text())
	if err != nil {
		s.debug("%s version=%d MOD_PARSE_ERROR", method, snapshot.Version)
		return
	}
	d.change = sampleEdit(snapshot, d.parsed)
	s.debug("%s version=%d requires=%d sample=%t", method, snapshot.Version, len(d.parsed.Require), d.change != nil)
	if s.auto && d.queryable() {
		s.schedule(ctx, c, d, method == "textDocument/didChange", false)
	}
	if d.change == nil {
		return
	}
	if !s.refresh {
		d.ready = true
		return
	}
	// Simulate delayed data and exercise the client's refresh path.
	d.timer = time.AfterFunc(900*time.Millisecond, func() {
		s.mu.Lock()
		if s.shutdown || ctx.Err() != nil || s.docs[uri] != d {
			s.mu.Unlock()
			return
		}
		d.ready = true
		s.mu.Unlock()
		call, stop := context.WithTimeout(ctx, 5*time.Second)
		defer stop()
		err := c.Call(call, "workspace/inlayHint/refresh", nil, nil)
		s.debug("workspace/inlayHint/refresh acknowledged=%t", err == nil)
	})
}

// Handle preserves the receive order of document notifications. Client requests
// requiring a reply from the peer must not wait on this reader goroutine.
func (s *server) Handle(ctx context.Context, c *jsonrpc2.Conn, r *jsonrpc2.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fail := func(code int64, message string) {
		if !r.Notif {
			_ = c.ReplyWithError(ctx, r.ID, &jsonrpc2.Error{Code: code, Message: message})
		}
	}
	if r.Method == "exit" && r.Notif {
		s.exited = true
		_ = c.Close()
		return
	}
	if s.shutdown {
		fail(-32600, "server shut down")
		return
	}
	if r.Method == "initialize" && !r.Notif && s.encoding == "" {
		var init initializeParams
		if r.Params == nil || json.Unmarshal(*r.Params, &init) != nil {
			fail(-32602, "invalid initialize")
			return
		}
		_ = c.Reply(ctx, r.ID, s.initialize(init))
		return
	}
	if s.encoding == "" {
		fail(-32002, "not initialized")
		return
	}
	if r.Method == "shutdown" && !r.Notif {
		s.stop()
		if !s.workDone {
			_ = c.Reply(ctx, r.ID, nil)
			return
		}
		// Keep the RPC reader free for pending progress/create replies.
		s.workers.Add(1)
		go func() {
			defer s.workers.Done()
			s.progressTasks.Wait()
			_ = c.Reply(ctx, r.ID, nil)
		}()
		return
	}
	var p params
	invalid := r.Params != nil && json.Unmarshal(*r.Params, &p) != nil
	if r.Notif {
		switch r.Method {
		case "textDocument/didOpen", "textDocument/didChange", "textDocument/didSave", "textDocument/didClose":
			defer s.observeUpgrade(p.TextDocument.URI, r.Method)
			if invalid {
				// The last good snapshot no longer describes this buffer.
				s.invalidate(ctx, c, p.TextDocument.URI)
				return
			}
			s.sync(ctx, c, r.Method, p)
		case "$/cancelRequest":
			for _, doc := range s.docs {
				if doc.hover != nil && !doc.hover.replied && doc.hover.id == p.ID {
					doc.cancelHover()
				}
			}
			if !invalid && s.pending != nil && s.pending.id == p.ID {
				s.pending.cancel()
			}
			for _, u := range s.upgrades {
				if !invalid && u.id == p.ID {
					u.cancel()
				}
			}
		}
		return
	}
	if invalid {
		fail(-32602, "invalid params")
		return
	}
	uri := p.TextDocument.URI
	d := s.docs[uri]
	result := []object{}
	switch r.Method {
	case "textDocument/semanticTokens/full":
		data := d.semanticTokens()
		s.debug("%s count=%d", r.Method, len(data)/5)
		_ = c.Reply(ctx, r.ID, object{"data": data})
		return
	case "textDocument/hover":
		var hover object
		if d != nil && d.ready && d.change.Range.Contains(p.Position) {
			hover = object{"contents": object{"kind": "plaintext", "value": tooltip}, "range": d.change.Range}
		} else if d != nil && d.parsed != nil && d.parsed.Module != sampleModule {
			if s.requestNotes(ctx, c, r.ID, d, p.Position) {
				return
			}
			hover = d.status(p.Position)
		}
		s.debug("textDocument/hover matched=%t", hover != nil)
		_ = c.Reply(ctx, r.ID, hover)
		return
	case "textDocument/inlayHint":
		if d != nil && d.ready && p.Range.Contains(d.change.Range.End) {
			result = append(result, hint(d.change, newVersion, tooltip))
		} else if d != nil {
			result = d.hints(p.Range, time.Now())
		}
	case "textDocument/codeAction":
		if s.apply && d != nil && d.ready && p.Range.Start.Line == d.change.Range.Start.Line && (len(p.Context.Only) == 0 || slices.Contains(p.Context.Only, "quickfix")) {
			result = s.actions(uri, d)
		} else if d != nil && d.parsed != nil && d.parsed.Module != sampleModule && (len(p.Context.Only) == 0 || slices.Contains(p.Context.Only, "quickfix")) {
			if a := s.upgradeAction(d, p.Range.Start.Line); a != nil {
				result = append(result, a)
			}
			if d.queryable() {
				result = append(result, d.refreshAction())
			}
			if p.Range.Start.Line == 0 {
				result = append(result, d.displayActions()...)
			}
		}
	case "workspace/executeCommand":
		if p.Command == displayCommand {
			if len(p.Arguments) != 1 || !s.setDisplay(ctx, c, p.Arguments[0]) {
				fail(-32602, "invalid or stale display action")
			} else {
				_ = c.Reply(ctx, r.ID, nil)
			}
			return
		}
		if p.Command == upgradeCommand {
			if len(p.Arguments) != 1 || !s.startUpgrade(ctx, c, r.ID, p.Arguments[0]) {
				fail(-32602, "升级操作已失效或不可用，请保存两个文件后重新检查")
			}
			return
		}
		if p.Command == refreshCommand {
			if len(p.Arguments) != 1 || !s.refreshDocument(ctx, c, p.Arguments[0]) {
				fail(-32602, "invalid or stale refresh target")
			} else {
				_ = c.Reply(ctx, r.ID, nil)
			}
			return
		}
		if err := s.execute(ctx, c, r.ID, p); err != nil {
			fail(-32602, err.Error())
		}
		return
	default:
		fail(-32601, "method not found")
		return
	}
	s.debug("%s count=%d", r.Method, len(result))
	_ = c.Reply(ctx, r.ID, result)
}
