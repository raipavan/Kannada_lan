package lsp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
)

type testClient struct {
	t       *testing.T
	writer  io.WriteCloser
	reader  *bufio.Reader
	done    chan struct{}
	exitErr error
	nextID  int
}

func startTestServer(t *testing.T) *testClient {
	t.Helper()
	clientToSrvR, clientToSrvW := io.Pipe()
	srvToClientR, srvToClientW := io.Pipe()

	srv := NewServer(clientToSrvR, srvToClientW)
	c := &testClient{
		t:      t,
		writer: clientToSrvW,
		reader: bufio.NewReader(srvToClientR),
		done:   make(chan struct{}),
	}
	go func() {
		c.exitErr = srv.Serve()
		_ = srvToClientW.Close()
		close(c.done)
	}()

	t.Cleanup(func() {
		_ = clientToSrvW.Close()
		select {
		case <-c.done:
		case <-time.After(2 * time.Second):
			t.Error("LSP server did not exit within timeout")
		}
	})
	return c
}

func (c *testClient) send(v any) {
	c.t.Helper()
	body, err := json.Marshal(v)
	if err != nil {
		c.t.Fatalf("marshal request: %v", err)
	}
	msg := fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(body), body)
	if _, err := io.WriteString(c.writer, msg); err != nil {
		c.t.Fatalf("write message: %v", err)
	}
}

func (c *testClient) notify(method string, params any) {
	c.t.Helper()
	c.send(map[string]any{
		"jsonrpc": "2.0",
		"method":  method,
		"params":  params,
	})
}

func (c *testClient) request(method string, params any) int {
	c.t.Helper()
	c.nextID++
	id := c.nextID
	c.send(map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"method":  method,
		"params":  params,
	})
	return id
}

type rawRPCMsg struct {
	ID     *int            `json:"id,omitempty"`
	Method string          `json:"method,omitempty"`
	Params json.RawMessage `json:"params,omitempty"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *rpcError       `json:"error,omitempty"`
}

func (c *testClient) readMsg() rawRPCMsg {
	c.t.Helper()
	type res struct {
		msg rawRPCMsg
		err error
	}
	ch := make(chan res, 1)
	go func() {
		contentLen := -1
		for {
			line, err := c.reader.ReadString('\n')
			if err != nil {
				ch <- res{err: err}
				return
			}
			trimmed := strings.TrimRight(line, "\r\n")
			if trimmed == "" {
				break
			}
			if colon := strings.IndexByte(trimmed, ':'); colon > 0 {
				if strings.EqualFold(strings.TrimSpace(trimmed[:colon]), "content-length") {
					n, err := strconv.Atoi(strings.TrimSpace(trimmed[colon+1:]))
					if err != nil {
						ch <- res{err: err}
						return
					}
					contentLen = n
				}
			}
		}
		buf := make([]byte, contentLen)
		if _, err := io.ReadFull(c.reader, buf); err != nil {
			ch <- res{err: err}
			return
		}
		var m rawRPCMsg
		if err := json.Unmarshal(buf, &m); err != nil {
			ch <- res{err: err}
			return
		}
		ch <- res{msg: m}
	}()

	select {
	case r := <-ch:
		if r.err != nil {
			c.t.Fatalf("readMessage error: %v", r.err)
		}
		return r.msg
	case <-time.After(3 * time.Second):
		c.t.Fatal("timed out waiting for LSP message")
		return rawRPCMsg{}
	}
}

func (c *testClient) readResponseFor(id int) rawRPCMsg {
	c.t.Helper()
	for {
		msg := c.readMsg()
		if msg.ID != nil && *msg.ID == id {
			if msg.Error != nil {
				c.t.Fatalf("unexpected RPC error for id %d: %+v", id, msg.Error)
			}
			return msg
		}
	}
}

func (c *testClient) readNotification(method string) rawRPCMsg {
	c.t.Helper()
	for {
		msg := c.readMsg()
		if msg.Method == method {
			return msg
		}
	}
}

func (c *testClient) initialize(errLang string) initializeResult {
	c.t.Helper()
	params := map[string]any{}
	if errLang != "" {
		params["initializationOptions"] = map[string]any{
			"errorLanguage": errLang,
		}
	}
	id := c.request("initialize", params)
	msg := c.readResponseFor(id)
	var res initializeResult
	if err := json.Unmarshal(msg.Result, &res); err != nil {
		c.t.Fatalf("unmarshal initialize result: %v", err)
	}
	c.notify("initialized", map[string]any{})
	return res
}

func TestGraphemeColToUTF16(t *testing.T) {
	line := "ಇದು ಕನ್ನಡ = "
	// Graphemes:
	// 1: "ಇ" (1 UTF-16)
	// 2: "ದು" (2 UTF-16: ದ + ು)
	// 3: " " (1 UTF-16)
	// 4: "ಕ" (1 UTF-16)
	// Sum before col 4 = 1 + 2 + 1 = 4 UTF-16 units (NOT 3 graphemes!).
	got := graphemeColToUTF16(line, 4)
	want := len(utf16.Encode([]rune("ಇದು ")))
	if got != want {
		t.Fatalf("graphemeColToUTF16(%q, 4) = %d, want %d", line, got, want)
	}
	if got == 3 {
		t.Fatalf("graphemeColToUTF16 returned grapheme count instead of UTF-16 code units")
	}

	// Verify after "ಕನ್ನಡ" (which has conjunct ನ್ನ = 3 UTF-16 units).
	// Graphemes: 1:"ಇ" 2:"ದು" 3:" " 4:"ಕ" 5:"ನ್ನ" 6:"ಡ" 7:" " 8:"=" 9:" "
	gotMissing := graphemeColToUTF16(line, 10)
	wantMissing := len(utf16.Encode([]rune(line)))
	if gotMissing != wantMissing {
		t.Fatalf("graphemeColToUTF16(%q, 10) = %d, want %d", line, gotMissing, wantMissing)
	}
}

func TestInitializeAndShutdown(t *testing.T) {
	c := startTestServer(t)
	res := c.initialize("en")

	if res.ServerInfo.Name != "namma-lsp" || res.ServerInfo.Version != "0.2.0" {
		t.Fatalf("unexpected serverInfo: %+v", res.ServerInfo)
	}
	if res.Capabilities.TextDocumentSync != 1 {
		t.Fatalf("expected Full sync (1), got %d", res.Capabilities.TextDocumentSync)
	}
	if !res.Capabilities.HoverProvider || !res.Capabilities.DocumentSymbolProvider || !res.Capabilities.DefinitionProvider {
		t.Fatalf("missing required boolean capabilities: %+v", res.Capabilities)
	}
	if res.Capabilities.CompletionProvider == nil || res.Capabilities.SignatureHelpProvider == nil {
		t.Fatalf("missing completion/signatureHelp provider capabilities: %+v", res.Capabilities)
	}

	id := c.request("shutdown", nil)
	resp := c.readResponseFor(id)
	if string(resp.Result) != "null" {
		t.Fatalf("expected shutdown result null, got %s", string(resp.Result))
	}
	c.notify("exit", nil)

	select {
	case <-c.done:
		if c.exitErr != nil {
			t.Fatalf("expected nil exit error, got %v", c.exitErr)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("server did not exit cleanly after shutdown+exit")
	}
}

func TestDiagnosticsUTF16AndErrorLang(t *testing.T) {
	c := startTestServer(t)
	c.initialize("en")

	uri := "file:///test_diag.nk"
	src := "ಇದು ಕನ್ನಡ = missing_var"
	c.notify("textDocument/didOpen", didOpenParams{
		TextDocument: textDocumentItem{
			URI:        uri,
			LanguageID: "namma",
			Version:    1,
			Text:       src,
		},
	})

	note := c.readNotification("textDocument/publishDiagnostics")
	var pub publishDiagnosticsParams
	if err := json.Unmarshal(note.Params, &pub); err != nil {
		t.Fatalf("unmarshal diagnostics: %v", err)
	}
	if pub.URI != uri {
		t.Fatalf("got URI %q, want %q", pub.URI, uri)
	}
	if len(pub.Diagnostics) != 1 {
		t.Fatalf("expected 1 diagnostic, got %d: %+v", len(pub.Diagnostics), pub.Diagnostics)
	}
	d := pub.Diagnostics[0]
	if d.Severity != 1 || d.Source != "namma" {
		t.Fatalf("unexpected diagnostic meta: %+v", d)
	}
	wantStart := len(utf16.Encode([]rune("ಇದು ಕನ್ನಡ = ")))
	if d.Range.Start.Line != 0 || d.Range.Start.Character != wantStart {
		t.Fatalf("diagnostic start = (%d,%d), want (0,%d)", d.Range.Start.Line, d.Range.Start.Character, wantStart)
	}
	// With errorLanguage="en", message should be English only (no Kannada line).
	if strings.Contains(d.Message, "\n") {
		t.Fatalf("expected single-language EN message, got: %q", d.Message)
	}

	// Closing should clear diagnostics.
	c.notify("textDocument/didClose", didCloseParams{
		TextDocument: textDocumentIdentifier{URI: uri},
	})
	cleared := c.readNotification("textDocument/publishDiagnostics")
	var clearedPub publishDiagnosticsParams
	if err := json.Unmarshal(cleared.Params, &clearedPub); err != nil {
		t.Fatalf("unmarshal cleared diagnostics: %v", err)
	}
	if len(clearedPub.Diagnostics) != 0 {
		t.Fatalf("expected empty diagnostics on close, got %+v", clearedPub.Diagnostics)
	}
}

func TestCompletionHoverSignatureHelp(t *testing.T) {
	c := startTestServer(t)
	c.initialize("both")

	uri := "file:///features.nk"
	src := strings.Join([]string{
		"ಹೇಳು(\"hi\")",
		"helu(\"hi\")",
		"badalisu(\"a\", ",
	}, "\n")
	c.notify("textDocument/didOpen", didOpenParams{
		TextDocument: textDocumentItem{
			URI:        uri,
			LanguageID: "namma",
			Version:    1,
			Text:       src,
		},
	})
	_ = c.readNotification("textDocument/publishDiagnostics")

	// Completion
	compID := c.request("textDocument/completion", textDocumentPositionParams{
		TextDocument: textDocumentIdentifier{URI: uri},
		Position:     position{Line: 0, Character: 0},
	})
	compMsg := c.readResponseFor(compID)
	var items []completionItem
	if err := json.Unmarshal(compMsg.Result, &items); err != nil {
		t.Fatalf("unmarshal completion: %v", err)
	}
	foundHelu := false
	for _, it := range items {
		if it.Label == "ಹೇಳು" {
			foundHelu = true
			if !strings.Contains(it.FilterText, "helu") {
				t.Fatalf("expected ಹೇಳು filterText to contain 'helu', got %q", it.FilterText)
			}
			if it.Kind != completionKindFunction {
				t.Fatalf("expected ಹೇಳು kind=3 (Function), got %d", it.Kind)
			}
			break
		}
	}
	if !foundHelu {
		t.Fatal("completion items missing Kannada 'ಹೇಳು'")
	}

	// Hover on Kannada ಹೇಳು
	hovKnID := c.request("textDocument/hover", textDocumentPositionParams{
		TextDocument: textDocumentIdentifier{URI: uri},
		Position:     position{Line: 0, Character: 1},
	})
	var hovKn hoverResult
	if err := json.Unmarshal(c.readResponseFor(hovKnID).Result, &hovKn); err != nil {
		t.Fatalf("unmarshal hover KN: %v", err)
	}
	if !strings.Contains(hovKn.Contents.Value, "**ಹೇಳು / helu**") || !strings.Contains(hovKn.Contents.Value, "helu(...values)") {
		t.Fatalf("unexpected Kannada hover content: %q", hovKn.Contents.Value)
	}

	// Hover on Kanglish helu
	hovEnID := c.request("textDocument/hover", textDocumentPositionParams{
		TextDocument: textDocumentIdentifier{URI: uri},
		Position:     position{Line: 1, Character: 2},
	})
	var hovEn hoverResult
	if err := json.Unmarshal(c.readResponseFor(hovEnID).Result, &hovEn); err != nil {
		t.Fatalf("unmarshal hover EN: %v", err)
	}
	if !strings.Contains(hovEn.Contents.Value, "**ಹೇಳು / helu**") {
		t.Fatalf("unexpected Kanglish hover content: %q", hovEn.Contents.Value)
	}

	// SignatureHelp on `badalisu("a", `
	sigLine := `badalisu("a", `
	sigID := c.request("textDocument/signatureHelp", textDocumentPositionParams{
		TextDocument: textDocumentIdentifier{URI: uri},
		Position:     position{Line: 2, Character: len(utf16.Encode([]rune(sigLine)))},
	})
	var sig signatureHelp
	if err := json.Unmarshal(c.readResponseFor(sigID).Result, &sig); err != nil {
		t.Fatalf("unmarshal signatureHelp: %v", err)
	}
	if len(sig.Signatures) != 1 {
		t.Fatalf("expected 1 signature, got %d", len(sig.Signatures))
	}
	if sig.ActiveParameter != 1 || sig.Signatures[0].ActiveParameter != 1 {
		t.Fatalf("expected activeParameter=1, got %d (sig: %d)", sig.ActiveParameter, sig.Signatures[0].ActiveParameter)
	}
	if !strings.Contains(sig.Signatures[0].Label, "badalisu") {
		t.Fatalf("unexpected signature label: %q", sig.Signatures[0].Label)
	}
}

func TestDocumentSymbolAndDefinition(t *testing.T) {
	c := startTestServer(t)
	c.initialize("both")

	uri := "file:///factorial.nk"
	src := strings.Join([]string{
		"kelsa factorial(n):",
		"    ondvele n <= 1:",
		"        vapas 1",
		"    vapas n * factorial(n - 1)",
		"",
		"idu result = factorial(5)",
		"helu(result)",
	}, "\n")
	c.notify("textDocument/didOpen", didOpenParams{
		TextDocument: textDocumentItem{
			URI:        uri,
			LanguageID: "namma",
			Version:    1,
			Text:       src,
		},
	})
	note := c.readNotification("textDocument/publishDiagnostics")
	var pub publishDiagnosticsParams
	if err := json.Unmarshal(note.Params, &pub); err != nil {
		t.Fatalf("unmarshal diagnostics: %v", err)
	}
	if len(pub.Diagnostics) != 0 {
		t.Fatalf("expected valid factorial program with 0 diagnostics, got %+v", pub.Diagnostics)
	}

	// documentSymbol
	symID := c.request("textDocument/documentSymbol", documentSymbolParams{
		TextDocument: textDocumentIdentifier{URI: uri},
	})
	var syms []documentSymbol
	if err := json.Unmarshal(c.readResponseFor(symID).Result, &syms); err != nil {
		t.Fatalf("unmarshal documentSymbol: %v", err)
	}
	var foundFunc, foundVar bool
	for _, s := range syms {
		if s.Name == "factorial" && s.Kind == symbolKindFunction && s.SelectionRange.Start.Line == 0 && s.SelectionRange.Start.Character == 6 {
			foundFunc = true
		}
		if s.Name == "result" && s.Kind == symbolKindVariable && s.SelectionRange.Start.Line == 5 && s.SelectionRange.Start.Character == 4 {
			foundVar = true
		}
	}
	if !foundFunc {
		t.Fatalf("documentSymbol did not locate 'factorial' accurately: %+v", syms)
	}
	if !foundVar {
		t.Fatalf("documentSymbol did not locate 'result' accurately: %+v", syms)
	}

	// definition on call `factorial(5)` at line 5, char 15
	defID := c.request("textDocument/definition", textDocumentPositionParams{
		TextDocument: textDocumentIdentifier{URI: uri},
		Position:     position{Line: 5, Character: 15},
	})
	var loc location
	if err := json.Unmarshal(c.readResponseFor(defID).Result, &loc); err != nil {
		t.Fatalf("unmarshal definition: %v", err)
	}
	if loc.URI != uri || loc.Range.Start.Line != 0 || loc.Range.Start.Character != 6 {
		t.Fatalf("unexpected definition location for factorial: %+v", loc)
	}
}
