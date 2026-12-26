package lsp

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf16"

	"github.com/namma-kannada/namma/internal/ast"
	"github.com/namma-kannada/namma/internal/compiler"
	"github.com/namma-kannada/namma/internal/diag"
	"github.com/namma-kannada/namma/internal/docs"
	"github.com/namma-kannada/namma/internal/lexer"
	"github.com/namma-kannada/namma/internal/parser"
	"github.com/namma-kannada/namma/internal/textutil"
)

const (
	serverName    = "namma-lsp"
	serverVersion = "0.2.0"

	// LSP CompletionItemKind values.
	completionKindFunction = 3
	completionKindVariable = 6
	completionKindValue    = 12
	completionKindKeyword  = 14

	// LSP SymbolKind values.
	symbolKindFunction = 12
	symbolKindVariable = 13

	// LSP DiagnosticSeverity values.
	severityError = 1

	// JSON-RPC error codes.
	errCodeMethodNotFound = -32601
	errCodeInvalidParams  = -32602
)

type docState struct {
	text    string
	lastAST *ast.Program
}

// Server is a dependency-free JSON-RPC 2.0 Language Server for Namma Kannada.
type Server struct {
	in       *bufio.Reader
	out      io.Writer
	writeMu  sync.Mutex
	docs     map[string]*docState
	errLang  diag.ErrorLang
	shutdown bool
}

// NewServer constructs a new LSP server reading from in and writing to out.
// No debug logs are ever written to out.
func NewServer(in io.Reader, out io.Writer) *Server {
	return &Server{
		in:      bufio.NewReader(in),
		out:     out,
		docs:    make(map[string]*docState),
		errLang: diag.LangBoth,
	}
}

// --- JSON-RPC 2.0 wire types ---

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

// rpcNullResponse ensures `"result": null` is emitted instead of being omitted.
type rpcNullResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result"`
}

type rpcNotification struct {
	JSONRPC string `json:"jsonrpc"`
	Method  string `json:"method"`
	Params  any    `json:"params"`
}

// --- LSP protocol types ---

type position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type lspRange struct {
	Start position `json:"start"`
	End   position `json:"end"`
}

type location struct {
	URI   string   `json:"uri"`
	Range lspRange `json:"range"`
}

type markupContent struct {
	Kind  string `json:"kind"`
	Value string `json:"value"`
}

type textDocumentIdentifier struct {
	URI string `json:"uri"`
}

type versionedTextDocumentIdentifier struct {
	URI     string `json:"uri"`
	Version int    `json:"version"`
}

type textDocumentItem struct {
	URI        string `json:"uri"`
	LanguageID string `json:"languageId"`
	Version    int    `json:"version"`
	Text       string `json:"text"`
}

type textDocumentPositionParams struct {
	TextDocument textDocumentIdentifier `json:"textDocument"`
	Position     position               `json:"position"`
}

type initializeParams struct {
	InitializationOptions *struct {
		ErrorLanguage string `json:"errorLanguage"`
	} `json:"initializationOptions,omitempty"`
}

type initializeResult struct {
	Capabilities serverCapabilities `json:"capabilities"`
	ServerInfo   serverInfo         `json:"serverInfo"`
}

type serverInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type completionOptions struct {
	TriggerCharacters []string `json:"triggerCharacters,omitempty"`
}

type signatureHelpOptions struct {
	TriggerCharacters []string `json:"triggerCharacters,omitempty"`
}

type serverCapabilities struct {
	TextDocumentSync       int                  `json:"textDocumentSync"`
	CompletionProvider     *completionOptions   `json:"completionProvider,omitempty"`
	HoverProvider          bool                 `json:"hoverProvider"`
	SignatureHelpProvider  *signatureHelpOptions `json:"signatureHelpProvider,omitempty"`
	DocumentSymbolProvider bool                 `json:"documentSymbolProvider"`
	DefinitionProvider     bool                 `json:"definitionProvider"`
}

type didOpenParams struct {
	TextDocument textDocumentItem `json:"textDocument"`
}

type contentChangeEvent struct {
	Text string `json:"text"`
}

type didChangeParams struct {
	TextDocument   versionedTextDocumentIdentifier `json:"textDocument"`
	ContentChanges []contentChangeEvent            `json:"contentChanges"`
}

type didCloseParams struct {
	TextDocument textDocumentIdentifier `json:"textDocument"`
}

type diagnostic struct {
	Range    lspRange `json:"range"`
	Severity int      `json:"severity"`
	Code     string   `json:"code,omitempty"`
	Source   string   `json:"source"`
	Message  string   `json:"message"`
}

type publishDiagnosticsParams struct {
	URI         string       `json:"uri"`
	Diagnostics []diagnostic `json:"diagnostics"`
}

type completionItem struct {
	Label         string         `json:"label"`
	Kind          int            `json:"kind"`
	Detail        string         `json:"detail,omitempty"`
	FilterText    string         `json:"filterText,omitempty"`
	InsertText    string         `json:"insertText,omitempty"`
	Documentation *markupContent `json:"documentation,omitempty"`
}

type hoverResult struct {
	Contents markupContent `json:"contents"`
	Range    *lspRange     `json:"range,omitempty"`
}

type parameterInformation struct {
	Label string `json:"label"`
}

type signatureInformation struct {
	Label           string                 `json:"label"`
	Documentation   *markupContent         `json:"documentation,omitempty"`
	Parameters      []parameterInformation `json:"parameters,omitempty"`
	ActiveParameter int                    `json:"activeParameter"`
}

type signatureHelp struct {
	Signatures      []signatureInformation `json:"signatures"`
	ActiveSignature int                    `json:"activeSignature"`
	ActiveParameter int                    `json:"activeParameter"`
}

type documentSymbol struct {
	Name           string   `json:"name"`
	Detail         string   `json:"detail,omitempty"`
	Kind           int      `json:"kind"`
	Range          lspRange `json:"range"`
	SelectionRange lspRange `json:"selectionRange"`
}

type documentSymbolParams struct {
	TextDocument textDocumentIdentifier `json:"textDocument"`
}

// --- Framing & main loop ---

func (s *Server) readMessage() ([]byte, error) {
	contentLength := -1
	for {
		line, err := s.in.ReadString('\n')
		if err != nil {
			return nil, err
		}
		trimmed := strings.TrimRight(line, "\r\n")
		if trimmed == "" {
			break
		}
		if colon := strings.IndexByte(trimmed, ':'); colon > 0 {
			name := strings.ToLower(strings.TrimSpace(trimmed[:colon]))
			val := strings.TrimSpace(trimmed[colon+1:])
			if name == "content-length" {
				n, convErr := strconv.Atoi(val)
				if convErr != nil || n < 0 {
					return nil, fmt.Errorf("invalid Content-Length header: %q", val)
				}
				contentLength = n
			}
		}
	}
	if contentLength < 0 {
		return nil, errors.New("missing Content-Length header")
	}
	body := make([]byte, contentLength)
	if _, err := io.ReadFull(s.in, body); err != nil {
		return nil, err
	}
	return body, nil
}

func (s *Server) writeMessage(v any) error {
	payload, err := json.Marshal(v)
	if err != nil {
		return err
	}
	header := fmt.Sprintf("Content-Length: %d\r\n\r\n", len(payload))
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if _, err := io.WriteString(s.out, header); err != nil {
		return err
	}
	_, err = s.out.Write(payload)
	return err
}

func (s *Server) sendResult(id json.RawMessage, result any) error {
	if result == nil {
		return s.writeMessage(rpcNullResponse{
			JSONRPC: "2.0",
			ID:      id,
			Result:  nil,
		})
	}
	return s.writeMessage(rpcResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
	})
}

func (s *Server) sendError(id json.RawMessage, code int, msg string) error {
	return s.writeMessage(rpcResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error:   &rpcError{Code: code, Message: msg},
	})
}

func (s *Server) sendNotification(method string, params any) error {
	return s.writeMessage(rpcNotification{
		JSONRPC: "2.0",
		Method:  method,
		Params:  params,
	})
}

// Serve runs the JSON-RPC message loop until EOF or an "exit" notification.
func (s *Server) Serve() error {
	for {
		raw, err := s.readMessage()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
		var req rpcRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			continue
		}
		done, err := s.dispatch(&req)
		if err != nil {
			return err
		}
		if done {
			return nil
		}
	}
}

func hasID(id json.RawMessage) bool {
	return len(id) > 0 && string(id) != "null"
}

func (s *Server) dispatch(req *rpcRequest) (bool, error) {
	switch req.Method {
	case "initialize":
		return false, s.handleInitialize(req)
	case "initialized":
		return false, nil
	case "shutdown":
		s.shutdown = true
		return false, s.sendResult(req.ID, nil)
	case "exit":
		return true, nil
	case "textDocument/didOpen":
		return false, s.handleDidOpen(req)
	case "textDocument/didChange":
		return false, s.handleDidChange(req)
	case "textDocument/didClose":
		return false, s.handleDidClose(req)
	case "textDocument/completion":
		return false, s.handleCompletion(req)
	case "textDocument/hover":
		return false, s.handleHover(req)
	case "textDocument/signatureHelp":
		return false, s.handleSignatureHelp(req)
	case "textDocument/documentSymbol":
		return false, s.handleDocumentSymbol(req)
	case "textDocument/definition":
		return false, s.handleDefinition(req)
	default:
		if hasID(req.ID) {
			return false, s.sendError(req.ID, errCodeMethodNotFound, "method not found: "+req.Method)
		}
		return false, nil
	}
}

// --- Handlers ---

func (s *Server) handleInitialize(req *rpcRequest) error {
	var params initializeParams
	if len(req.Params) > 0 {
		_ = json.Unmarshal(req.Params, &params)
	}
	if params.InitializationOptions != nil && params.InitializationOptions.ErrorLanguage != "" {
		s.errLang = diag.ParseErrorLang(params.InitializationOptions.ErrorLanguage)
	}
	res := initializeResult{
		Capabilities: serverCapabilities{
			TextDocumentSync: 1, // Full
			CompletionProvider: &completionOptions{
				TriggerCharacters: []string{"."},
			},
			HoverProvider: true,
			SignatureHelpProvider: &signatureHelpOptions{
				TriggerCharacters: []string{"(", ","},
			},
			DocumentSymbolProvider: true,
			DefinitionProvider:     true,
		},
		ServerInfo: serverInfo{
			Name:    serverName,
			Version: serverVersion,
		},
	}
	return s.sendResult(req.ID, res)
}

func (s *Server) handleDidOpen(req *rpcRequest) error {
	var params didOpenParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return nil
	}
	doc := &docState{text: textutil.NormalizeKannadaNFC(params.TextDocument.Text)}
	s.docs[params.TextDocument.URI] = doc
	return s.analyzeAndPublish(params.TextDocument.URI, doc)
}

func (s *Server) handleDidChange(req *rpcRequest) error {
	var params didChangeParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return nil
	}
	if len(params.ContentChanges) == 0 {
		return nil
	}
	doc, ok := s.docs[params.TextDocument.URI]
	if !ok {
		doc = &docState{}
		s.docs[params.TextDocument.URI] = doc
	}
	// Full sync: use the latest full document text.
	doc.text = textutil.NormalizeKannadaNFC(params.ContentChanges[len(params.ContentChanges)-1].Text)
	return s.analyzeAndPublish(params.TextDocument.URI, doc)
}

func (s *Server) handleDidClose(req *rpcRequest) error {
	var params didCloseParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return nil
	}
	delete(s.docs, params.TextDocument.URI)
	return s.sendNotification("textDocument/publishDiagnostics", publishDiagnosticsParams{
		URI:         params.TextDocument.URI,
		Diagnostics: []diagnostic{},
	})
}

func (s *Server) analyzeAndPublish(uri string, doc *docState) error {
	diags := []diagnostic{}

	toks, lerr := lexer.Tokenize(doc.text)
	if lerr != nil {
		diags = append(diags, s.nammaErrorToDiagnostic(doc.text, lerr))
		return s.sendNotification("textDocument/publishDiagnostics", publishDiagnosticsParams{
			URI:         uri,
			Diagnostics: diags,
		})
	}

	prog, perr := parser.Parse(toks, doc.text)
	if perr != nil {
		diags = append(diags, s.nammaErrorToDiagnostic(doc.text, perr))
		return s.sendNotification("textDocument/publishDiagnostics", publishDiagnosticsParams{
			URI:         uri,
			Diagnostics: diags,
		})
	}

	doc.lastAST = prog

	comp := compiler.New()
	if cerr := comp.Compile(prog, doc.text); cerr != nil {
		diags = append(diags, s.nammaErrorToDiagnostic(doc.text, cerr))
	}

	return s.sendNotification("textDocument/publishDiagnostics", publishDiagnosticsParams{
		URI:         uri,
		Diagnostics: diags,
	})
}

func (s *Server) nammaErrorToDiagnostic(source string, nerr *diag.NammaError) diagnostic {
	lines := strings.Split(source, "\n")
	lineIdx := nerr.Line - 1
	if lineIdx < 0 {
		lineIdx = 0
	}
	var line string
	if lineIdx < len(lines) {
		line = lines[lineIdx]
	}

	startChar := graphemeColToUTF16(line, nerr.Col)
	endChar := tokenEndUTF16(line, startChar)

	var msg string
	switch s.errLang {
	case diag.LangKN:
		msg = nerr.KnMessage
	case diag.LangEN:
		msg = nerr.EnMessage
	default:
		msg = nerr.KnMessage + "\n" + nerr.EnMessage
	}

	return diagnostic{
		Range: lspRange{
			Start: position{Line: lineIdx, Character: startChar},
			End:   position{Line: lineIdx, Character: endChar},
		},
		Severity: severityError,
		Code:     string(nerr.Kind),
		Source:   "namma",
		Message:  msg,
	}
}

func (s *Server) handleCompletion(req *rpcRequest) error {
	var params textDocumentPositionParams
	if len(req.Params) > 0 {
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return s.sendError(req.ID, errCodeInvalidParams, err.Error())
		}
	}

	items := make([]completionItem, 0, len(docs.Catalog)*2+8)
	seen := make(map[string]bool, len(docs.Catalog)*2)

	for i := range docs.Catalog {
		entry := &docs.Catalog[i]
		if len(entry.Spellings) == 0 {
			continue
		}
		sp := entry.Spellings[0]
		kind := completionKindForEntry(entry.Kind)
		docMD := &markupContent{
			Kind:  "markdown",
			Value: formatEntryMarkdown(entry),
		}

		// Primary Kannada item.
		items = append(items, completionItem{
			Label:         sp.Kannada,
			Kind:          kind,
			Detail:        sp.Kanglish + " — " + entry.Signature,
			FilterText:    sp.Kanglish + " " + sp.Kannada,
			InsertText:    sp.Kannada,
			Documentation: docMD,
		})
		seen[textutil.NormalizeKannadaNFC(sp.Kannada)] = true

		// Secondary Kanglish item.
		items = append(items, completionItem{
			Label:         sp.Kanglish,
			Kind:          kind,
			Detail:        sp.Kannada + " — " + entry.Signature,
			FilterText:    sp.Kanglish,
			InsertText:    sp.Kanglish,
			Documentation: docMD,
		})
		seen[textutil.NormalizeKannadaNFC(sp.Kanglish)] = true
	}

	if doc, ok := s.docs[params.TextDocument.URI]; ok && doc.lastAST != nil {
		for _, sym := range collectUserSymbols(doc.text, doc.lastAST, false) {
			norm := textutil.NormalizeKannadaNFC(sym.name)
			if seen[norm] {
				continue
			}
			seen[norm] = true
			if sym.isFunc {
				sig := sym.name + "(" + strings.Join(sym.params, ", ") + ")"
				items = append(items, completionItem{
					Label:      sym.name,
					Kind:       completionKindFunction,
					Detail:     sig,
					FilterText: sym.name,
					InsertText: sym.name,
				})
			} else {
				items = append(items, completionItem{
					Label:      sym.name,
					Kind:       completionKindVariable,
					Detail:     "variable",
					FilterText: sym.name,
					InsertText: sym.name,
				})
			}
		}
	}

	return s.sendResult(req.ID, items)
}

func (s *Server) handleHover(req *rpcRequest) error {
	var params textDocumentPositionParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return s.sendError(req.ID, errCodeInvalidParams, err.Error())
	}
	doc, ok := s.docs[params.TextDocument.URI]
	if !ok {
		return s.sendResult(req.ID, nil)
	}
	line, ok := getLine(doc.text, params.Position.Line)
	if !ok {
		return s.sendResult(req.ID, nil)
	}
	word, startUTF16, endUTF16 := wordAtPosition(line, params.Position.Character)
	if word == "" {
		return s.sendResult(req.ID, nil)
	}
	rng := &lspRange{
		Start: position{Line: params.Position.Line, Character: startUTF16},
		End:   position{Line: params.Position.Line, Character: endUTF16},
	}

	if entry, found := docs.ByWord(word); found {
		return s.sendResult(req.ID, hoverResult{
			Contents: markupContent{
				Kind:  "markdown",
				Value: formatEntryMarkdown(entry),
			},
			Range: rng,
		})
	}

	if doc.lastAST != nil {
		norm := textutil.NormalizeKannadaNFC(word)
		for _, sym := range collectUserSymbols(doc.text, doc.lastAST, false) {
			if textutil.NormalizeKannadaNFC(sym.name) != norm {
				continue
			}
			var md string
			if sym.isFunc {
				sig := fmt.Sprintf("%s(%s)", sym.name, strings.Join(sym.params, ", "))
				md = fmt.Sprintf("**%s**\n\n`%s`\n\nಬಳಕೆದಾರರು ವ್ಯಾಖ್ಯಾನಿಸಿದ ಕಾರ್ಯ.\n\nUser-defined function.", sym.name, sig)
			} else {
				md = fmt.Sprintf("**%s**\n\nಬಳಕೆದಾರರ ವೇರಿಯಬಲ್.\n\nUser-defined variable.", sym.name)
			}
			return s.sendResult(req.ID, hoverResult{
				Contents: markupContent{
					Kind:  "markdown",
					Value: md,
				},
				Range: rng,
			})
		}
	}

	return s.sendResult(req.ID, nil)
}

func (s *Server) handleSignatureHelp(req *rpcRequest) error {
	var params textDocumentPositionParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return s.sendError(req.ID, errCodeInvalidParams, err.Error())
	}
	doc, ok := s.docs[params.TextDocument.URI]
	if !ok {
		return s.sendResult(req.ID, nil)
	}
	line, ok := getLine(doc.text, params.Position.Line)
	if !ok {
		return s.sendResult(req.ID, nil)
	}

	callee, activeParam, found := enclosingCall(line, params.Position.Character)
	if !found || callee == "" {
		return s.sendResult(req.ID, nil)
	}

	if entry, ok := docs.ByWord(callee); ok && (entry.Kind == docs.KindBuiltin || len(entry.Params) > 0) {
		pInfos := make([]parameterInformation, 0, len(entry.Params))
		for _, p := range entry.Params {
			pInfos = append(pInfos, parameterInformation{Label: p})
		}
		if len(pInfos) > 0 && activeParam >= len(pInfos) {
			activeParam = len(pInfos) - 1
		}
		sigInfo := signatureInformation{
			Label: entry.Signature,
			Documentation: &markupContent{
				Kind:  "markdown",
				Value: formatEntryMarkdown(entry),
			},
			Parameters:      pInfos,
			ActiveParameter: activeParam,
		}
		return s.sendResult(req.ID, signatureHelp{
			Signatures:      []signatureInformation{sigInfo},
			ActiveSignature: 0,
			ActiveParameter: activeParam,
		})
	}

	if doc.lastAST != nil {
		norm := textutil.NormalizeKannadaNFC(callee)
		for _, sym := range collectUserSymbols(doc.text, doc.lastAST, false) {
			if !sym.isFunc || textutil.NormalizeKannadaNFC(sym.name) != norm {
				continue
			}
			pInfos := make([]parameterInformation, 0, len(sym.params))
			for _, p := range sym.params {
				pInfos = append(pInfos, parameterInformation{Label: p})
			}
			if len(pInfos) > 0 && activeParam >= len(pInfos) {
				activeParam = len(pInfos) - 1
			}
			sigInfo := signatureInformation{
				Label:           fmt.Sprintf("%s(%s)", sym.name, strings.Join(sym.params, ", ")),
				Parameters:      pInfos,
				ActiveParameter: activeParam,
			}
			return s.sendResult(req.ID, signatureHelp{
				Signatures:      []signatureInformation{sigInfo},
				ActiveSignature: 0,
				ActiveParameter: activeParam,
			})
		}
	}

	return s.sendResult(req.ID, nil)
}

func (s *Server) handleDocumentSymbol(req *rpcRequest) error {
	var params documentSymbolParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return s.sendError(req.ID, errCodeInvalidParams, err.Error())
	}
	doc, ok := s.docs[params.TextDocument.URI]
	if !ok || doc.lastAST == nil {
		return s.sendResult(req.ID, []documentSymbol{})
	}

	userSyms := collectUserSymbols(doc.text, doc.lastAST, true)
	out := make([]documentSymbol, 0, len(userSyms))
	for _, sym := range userSyms {
		kind := symbolKindVariable
		detail := ""
		if sym.isFunc {
			kind = symbolKindFunction
			detail = "(" + strings.Join(sym.params, ", ") + ")"
		}
		out = append(out, documentSymbol{
			Name:           sym.name,
			Detail:         detail,
			Kind:           kind,
			Range:          sym.nameRange,
			SelectionRange: sym.nameRange,
		})
	}
	return s.sendResult(req.ID, out)
}

func (s *Server) handleDefinition(req *rpcRequest) error {
	var params textDocumentPositionParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return s.sendError(req.ID, errCodeInvalidParams, err.Error())
	}
	doc, ok := s.docs[params.TextDocument.URI]
	if !ok || doc.lastAST == nil {
		return s.sendResult(req.ID, nil)
	}
	line, ok := getLine(doc.text, params.Position.Line)
	if !ok {
		return s.sendResult(req.ID, nil)
	}
	word, _, _ := wordAtPosition(line, params.Position.Character)
	if word == "" {
		return s.sendResult(req.ID, nil)
	}

	norm := textutil.NormalizeKannadaNFC(word)
	syms := collectUserSymbols(doc.text, doc.lastAST, false)

	// Prefer function definitions if a name matches.
	for _, sym := range syms {
		if sym.isFunc && textutil.NormalizeKannadaNFC(sym.name) == norm {
			return s.sendResult(req.ID, location{
				URI:   params.TextDocument.URI,
				Range: sym.nameRange,
			})
		}
	}
	for _, sym := range syms {
		if !sym.isFunc && textutil.NormalizeKannadaNFC(sym.name) == norm {
			return s.sendResult(req.ID, location{
				URI:   params.TextDocument.URI,
				Range: sym.nameRange,
			})
		}
	}

	return s.sendResult(req.ID, nil)
}

// --- Formatting & catalog helpers ---

func completionKindForEntry(k docs.Kind) int {
	switch k {
	case docs.KindKeyword:
		return completionKindKeyword
	case docs.KindBuiltin:
		return completionKindFunction
	case docs.KindLiteral:
		return completionKindValue
	default:
		return completionKindKeyword
	}
}

func formatEntryMarkdown(entry *docs.Entry) string {
	sp := entry.Spellings[0]
	var b strings.Builder
	fmt.Fprintf(&b, "**%s / %s**\n\n", sp.Kannada, sp.Kanglish)
	if entry.Signature != "" {
		fmt.Fprintf(&b, "`%s`\n\n", entry.Signature)
	}
	if entry.DescKn != "" {
		b.WriteString(entry.DescKn)
		b.WriteString("\n\n")
	}
	if entry.DescEn != "" {
		b.WriteString(entry.DescEn)
	}
	if entry.Example != "" {
		b.WriteString("\n\n```namma\n")
		b.WriteString(entry.Example)
		b.WriteString("\n```")
	}
	return b.String()
}

// --- UTF-16 & grapheme coordinate helpers ---

func utf16Len(s string) int {
	return len(utf16.Encode([]rune(s)))
}

// graphemeColToUTF16 converts a 1-based Kannada akshara/grapheme column
// (as emitted by NammaError.Col and Token.Col) into a 0-based UTF-16 code unit offset.
func graphemeColToUTF16(line string, graphemeCol int) int {
	if graphemeCol <= 1 {
		return 0
	}
	clusters := textutil.SplitGraphemes(line)
	total := 0
	limit := graphemeCol - 1
	if limit > len(clusters) {
		limit = len(clusters)
	}
	for i := 0; i < limit; i++ {
		total += utf16Len(clusters[i])
	}
	return total
}

// utf16ToRuneIndex converts a 0-based UTF-16 code unit offset into a rune index within line.
func utf16ToRuneIndex(line string, utf16Col int) int {
	if utf16Col <= 0 {
		return 0
	}
	runes := []rune(line)
	units := 0
	for i, r := range runes {
		if units >= utf16Col {
			return i
		}
		n := utf16.RuneLen(r)
		if n < 0 {
			n = 1
		}
		units += n
	}
	return len(runes)
}

func runeIndexToUTF16(line string, runeIdx int) int {
	runes := []rune(line)
	if runeIdx <= 0 {
		return 0
	}
	if runeIdx > len(runes) {
		runeIdx = len(runes)
	}
	return len(utf16.Encode(runes[:runeIdx]))
}

func isIdentChar(r rune) bool {
	return unicode.IsLetter(r) ||
		unicode.IsMark(r) ||
		unicode.IsDigit(r) ||
		r == '_' ||
		r == '\u200C' ||
		r == '\u200D'
}

func getLine(source string, lineIdx int) (string, bool) {
	if lineIdx < 0 {
		return "", false
	}
	lines := strings.Split(source, "\n")
	if lineIdx >= len(lines) {
		return "", false
	}
	return lines[lineIdx], true
}

func wordAtPosition(line string, utf16Col int) (string, int, int) {
	runes := []rune(line)
	if len(runes) == 0 {
		return "", utf16Col, utf16Col
	}
	idx := utf16ToRuneIndex(line, utf16Col)
	if idx >= len(runes) || !isIdentChar(runes[idx]) {
		if idx > 0 && isIdentChar(runes[idx-1]) {
			idx--
		} else {
			return "", utf16Col, utf16Col
		}
	}
	start := idx
	for start > 0 && isIdentChar(runes[start-1]) {
		start--
	}
	end := idx + 1
	for end < len(runes) && isIdentChar(runes[end]) {
		end++
	}
	return string(runes[start:end]), runeIndexToUTF16(line, start), runeIndexToUTF16(line, end)
}

func tokenEndUTF16(line string, startUTF16 int) int {
	runes := []rune(line)
	if len(runes) == 0 {
		return startUTF16
	}
	startRune := utf16ToRuneIndex(line, startUTF16)
	if startRune >= len(runes) {
		return runeIndexToUTF16(line, len(runes))
	}
	if isIdentChar(runes[startRune]) {
		end := startRune + 1
		for end < len(runes) && isIdentChar(runes[end]) {
			end++
		}
		return runeIndexToUTF16(line, end)
	}
	return runeIndexToUTF16(line, startRune+1)
}

type parenFrame struct {
	isCall     bool
	openIdx    int
	commaCount int
}

// enclosingCall finds the innermost unclosed '(' before utf16Col on line,
// ignoring delimiters inside string literals, and returns the callee identifier
// and the 0-based active parameter index (count of top-level commas).
func enclosingCall(line string, utf16Col int) (string, int, bool) {
	runes := []rune(line)
	limit := utf16ToRuneIndex(line, utf16Col)
	if limit > len(runes) {
		limit = len(runes)
	}

	var stack []parenFrame
	var inString rune
	escaped := false

	for i := 0; i < limit; i++ {
		r := runes[i]
		if inString != 0 {
			if escaped {
				escaped = false
				continue
			}
			if r == '\\' {
				escaped = true
				continue
			}
			if r == inString {
				inString = 0
			}
			continue
		}
		switch r {
		case '#':
			return "", 0, false
		case '"', '\'':
			inString = r
		case '(':
			stack = append(stack, parenFrame{isCall: true, openIdx: i})
		case '[', '{':
			stack = append(stack, parenFrame{isCall: false, openIdx: i})
		case ')', ']', '}':
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		case ',':
			if len(stack) > 0 {
				stack[len(stack)-1].commaCount++
			}
		}
	}

	for i := len(stack) - 1; i >= 0; i-- {
		if !stack[i].isCall {
			continue
		}
		// Walk backward from '(' skipping whitespace to extract the callee identifier.
		end := stack[i].openIdx
		for end > 0 && (runes[end-1] == ' ' || runes[end-1] == '\t') {
			end--
		}
		start := end
		for start > 0 && isIdentChar(runes[start-1]) {
			start--
		}
		if start < end {
			return string(runes[start:end]), stack[i].commaCount, true
		}
		return "", 0, false
	}
	return "", 0, false
}

// --- AST symbol collection ---

type userSymbol struct {
	name      string
	params    []string
	isFunc    bool
	nameRange lspRange
}

func symbolNameRange(source string, lineNum, startGraphemeCol int, name string) lspRange {
	lineIdx := lineNum - 1
	if lineIdx < 0 {
		lineIdx = 0
	}
	line, ok := getLine(source, lineIdx)
	if !ok {
		return lspRange{
			Start: position{Line: lineIdx, Character: 0},
			End:   position{Line: lineIdx, Character: 0},
		}
	}
	baseUTF16 := graphemeColToUTF16(line, startGraphemeCol)
	baseRune := utf16ToRuneIndex(line, baseUTF16)
	runes := []rune(line)
	nameRunes := []rune(textutil.NormalizeKannadaNFC(name))

	// Search for exact whole-identifier match starting at or after baseRune
	// (AST nodes for FuncDefStmt/VarDeclStmt/ForStmt store the keyword's Col).
	for i := baseRune; i+len(nameRunes) <= len(runes); i++ {
		if !matchRunes(runes[i:i+len(nameRunes)], nameRunes) {
			continue
		}
		leftOK := i == 0 || !isIdentChar(runes[i-1])
		rightOK := i+len(nameRunes) == len(runes) || !isIdentChar(runes[i+len(nameRunes)])
		if leftOK && rightOK {
			return lspRange{
				Start: position{Line: lineIdx, Character: runeIndexToUTF16(line, i)},
				End:   position{Line: lineIdx, Character: runeIndexToUTF16(line, i+len(nameRunes))},
			}
		}
	}

	// Fallback to the node's reported position.
	return lspRange{
		Start: position{Line: lineIdx, Character: baseUTF16},
		End:   position{Line: lineIdx, Character: baseUTF16 + utf16Len(name)},
	}
}

func matchRunes(a, b []rune) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func collectUserSymbols(source string, prog *ast.Program, topLevelOnly bool) []userSymbol {
	var out []userSymbol
	seenFunc := make(map[string]bool)
	seenVar := make(map[string]bool)

	var visit func(stmts []ast.Stmt, topLevel bool)
	visit = func(stmts []ast.Stmt, topLevel bool) {
		for _, stmt := range stmts {
			switch st := stmt.(type) {
			case *ast.FuncDefStmt:
				norm := textutil.NormalizeKannadaNFC(st.Name)
				if !seenFunc[norm] {
					seenFunc[norm] = true
					out = append(out, userSymbol{
						name:      st.Name,
						params:    st.Params,
						isFunc:    true,
						nameRange: symbolNameRange(source, st.Line, st.Col, st.Name),
					})
				}
				if !topLevelOnly {
					visit(st.Body, false)
				}
			case *ast.VarDeclStmt:
				norm := textutil.NormalizeKannadaNFC(st.Name)
				if !seenVar[norm] {
					seenVar[norm] = true
					out = append(out, userSymbol{
						name:      st.Name,
						isFunc:    false,
						nameRange: symbolNameRange(source, st.Line, st.Col, st.Name),
					})
				}
			case *ast.AssignStmt:
				norm := textutil.NormalizeKannadaNFC(st.Name)
				if !seenVar[norm] {
					seenVar[norm] = true
					out = append(out, userSymbol{
						name:      st.Name,
						isFunc:    false,
						nameRange: symbolNameRange(source, st.Line, st.Col, st.Name),
					})
				}
			case *ast.ForStmt:
				if !topLevelOnly {
					norm := textutil.NormalizeKannadaNFC(st.VarName)
					if !seenVar[norm] {
						seenVar[norm] = true
						out = append(out, userSymbol{
							name:      st.VarName,
							isFunc:    false,
							nameRange: symbolNameRange(source, st.Line, st.Col, st.VarName),
						})
					}
					visit(st.Body, false)
				}
			case *ast.IfStmt:
				if !topLevelOnly {
					visit(st.Body, false)
					for _, el := range st.ElifBranches {
						visit(el.Body, false)
					}
					visit(st.ElseBody, false)
				}
			case *ast.WhileStmt:
				if !topLevelOnly {
					visit(st.Body, false)
				}
			}
		}
	}

	visit(prog.Statements, true)
	return out
}
