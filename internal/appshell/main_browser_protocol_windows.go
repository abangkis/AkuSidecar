//go:build windows

package appshell

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/abangkis/AkuSidecar/internal/ownedrpc"
	"golang.org/x/sys/windows"
)

const mainBrowserSchema = "aku.main-browser-transport.v1"

type mainBrowserPipe struct {
	handles              [2]windows.Handle
	rawReader, rawWriter *os.File // Lifetime pins only. Go never reads/writes these.
	client               *mainBrowserClient
	argsv                []string
}
type mainBrowserClient struct {
	observeBatch func(BatchCallDiagnostic)
	diagnostic   *mainWorkerDiagnostic
	worker       *OwnedCommand
	rpc          *ownedrpc.Client
	control      *mainControlConn
	ready        chan error
	nonce        string
	once         sync.Once
}
type mainControlConn struct {
	handle windows.Handle
	ctx    context.Context
	cancel context.CancelFunc
}

func verifyMainAsset(path, expected string) error {
	if !filepath.IsAbs(path) || len(expected) != 64 {
		return errors.New("main browser packaged asset invalid")
	}
	f, err := os.Open(path)
	if err != nil {
		return errors.New("main browser packaged asset unavailable")
	}
	defer f.Close()
	hash := sha256.New()
	if _, err = io.Copy(hash, f); err != nil || hex.EncodeToString(hash.Sum(nil)) != expected {
		return errors.New("main browser asset pin rejected")
	}
	return nil
}
func newMainBrowserProtocolLaunch(parent context.Context, cfg MainBrowserTransportOptions) (captureProtocolLaunch, error) {
	if err := verifyMainAsset(cfg.Node, cfg.NodeSHA256); err != nil {
		return nil, err
	}
	if err := verifyMainAsset(cfg.Driver, cfg.DriverSHA256); err != nil {
		return nil, err
	}
	timeout := cfg.StartupTimeout
	if timeout <= 0 || timeout > 60*time.Second {
		timeout = 18 * time.Second
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	var nonce [24]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return nil, err
	}
	token := hex.EncodeToString(nonce[:])
	p := &mainBrowserPipe{}
	// Chrome inherits server endpoints. Go retains unread client copies; Node
	// receives ordinary stdio copies. A Node crash cannot publish CDP EOF.
	sa := &windows.SecurityAttributes{Length: uint32(unsafe.Sizeof(windows.SecurityAttributes{})), InheritHandle: 1}
	var inputRead, inputWrite, outputRead, outputWrite windows.Handle
	cleanupRaw := func() {
		for _, h := range []windows.Handle{inputRead, inputWrite, outputRead, outputWrite} {
			if h != 0 {
				windows.CloseHandle(h)
			}
		}
	}
	if err := windows.CreatePipe(&inputRead, &inputWrite, sa, 0); err != nil {
		return nil, err
	}
	if err := windows.CreatePipe(&outputRead, &outputWrite, sa, 0); err != nil {
		cleanupRaw()
		return nil, err
	}
	for _, h := range []windows.Handle{inputWrite, outputRead} {
		if err := windows.SetHandleInformation(h, windows.HANDLE_FLAG_INHERIT, 0); err != nil {
			cleanupRaw()
			return nil, err
		}
	}
	p.handles = [2]windows.Handle{inputRead, outputWrite}
	inputRead = 0
	outputWrite = 0
	p.rawWriter = os.NewFile(uintptr(inputWrite), "main-cdp-client-write-pin")
	inputWrite = 0
	p.rawReader = os.NewFile(uintptr(outputRead), "main-cdp-client-read-pin")
	outputRead = 0
	closeRaw := func() {
		p.rawReader.Close()
		p.rawWriter.Close()
		for i, h := range p.handles {
			if h != 0 {
				windows.CloseHandle(h)
				p.handles[i] = 0
			}
		}
	}
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		closeRaw()
		return nil, err
	}
	sd, err := windows.SecurityDescriptorFromString("D:P(A;;GA;;;" + user.User.Sid.String() + ")")
	if err != nil {
		closeRaw()
		return nil, err
	}
	acl := &windows.SecurityAttributes{Length: uint32(unsafe.Sizeof(windows.SecurityAttributes{})), SecurityDescriptor: sd}
	pipeName := `\\.\pipe\AkuBrowser.main-transport.` + token
	text, _ := windows.UTF16PtrFromString(pipeName)
	control, err := windows.CreateNamedPipe(text, windows.PIPE_ACCESS_DUPLEX|windows.FILE_FLAG_FIRST_PIPE_INSTANCE|windows.FILE_FLAG_OVERLAPPED, windows.PIPE_TYPE_BYTE|windows.PIPE_WAIT|0x8, 1, 65536, 65536, 0, acl)
	if err != nil {
		closeRaw()
		return nil, errors.New("main transport control pipe unavailable")
	}
	cmd := exec.Command(cfg.Node, cfg.Driver, pipeName, token)
	cmd.Stdin = p.rawReader
	cmd.Stdout = p.rawWriter
	cmd.Stderr = io.Discard
	worker, err := StartOwnedCommand(cmd)
	if err != nil {
		windows.CloseHandle(control)
		closeRaw()
		return nil, err
	}
	diagnostic := newMainWorkerDiagnostic(cfg.ObserveWorkerDiagnostic)
	// Closed is a broadcast after Wait and owned-tree drain; Done is a single
	// consumable result and must remain available to the lifecycle owner.
	go func() {
		<-worker.Closed()
		code := -1
		if worker.command.ProcessState != nil {
			code = worker.command.ProcessState.ExitCode()
		}
		diagnostic.exited(code, worker.cleanupErr)
	}()
	fail := func(err error) (captureProtocolLaunch, error) {
		diagnostic.intentional()
		worker.Terminate()
		wait, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		_ = worker.WaitForCleanup(wait)
		windows.CloseHandle(control)
		closeRaw()
		return nil, err
	}
	if err = connectMainTransportPipe(ctx, control, uint32(worker.PID())); err != nil {
		return fail(err)
	}
	life, stop := context.WithCancel(context.Background())
	conn := &mainControlConn{handle: control, ctx: life, cancel: stop}
	c := &mainBrowserClient{worker: worker, control: conn, rpc: ownedrpc.New(conn), ready: make(chan error, 1), nonce: token, diagnostic: diagnostic, observeBatch: cfg.ObserveBatchCall}
	p.client = c
	go c.read(conn)
	if json.NewEncoder(conn).Encode(map[string]any{"op": "main_transport_bootstrap", "schema": mainBrowserSchema, "nonce": token, "transport": "inherited-stdio"}) != nil {
		return fail(errors.New("main transport bootstrap write failed"))
	}
	select {
	case err = <-c.ready:
		if err != nil {
			return fail(err)
		}
	case <-ctx.Done():
		return fail(errors.New("main transport bootstrap timeout"))
	}
	in, _ := formatCDPPipeHandle(p.handles[0])
	out, _ := formatCDPPipeHandle(p.handles[1])
	p.argsv = []string{"--remote-debugging-pipe", "--remote-debugging-io-pipes=" + in + "," + out}
	return p, nil
}
func connectMainTransportPipe(ctx context.Context, h windows.Handle, pid uint32) error {
	_, err := mainControlOperation(ctx, h, func(ov *windows.Overlapped, _ *uint32) error { return windows.ConnectNamedPipe(h, ov) })
	if err != nil && err != windows.ERROR_PIPE_CONNECTED {
		return errors.New("main transport control connection failed")
	}
	var actual uint32
	proc := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetNamedPipeClientProcessId")
	ok, _, _ := proc.Call(uintptr(h), uintptr(unsafe.Pointer(&actual)))
	if ok == 0 || actual != pid {
		return errors.New("main transport client identity rejected")
	}
	return nil
}
func mainControlOperation(ctx context.Context, h windows.Handle, start func(*windows.Overlapped, *uint32) error) (uint32, error) {
	event, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return 0, err
	}
	defer windows.CloseHandle(event)
	ov := windows.Overlapped{HEvent: event}
	var n uint32
	err = start(&ov, &n)
	if err == windows.ERROR_IO_PENDING {
		for {
			if ctx.Err() != nil {
				windows.CancelIoEx(h, &ov)
				_ = windows.GetOverlappedResult(h, &ov, &n, true)
				return n, ctx.Err()
			}
			state, e := windows.WaitForSingleObject(event, 20)
			if e != nil {
				return n, e
			}
			if state == windows.WAIT_OBJECT_0 {
				err = windows.GetOverlappedResult(h, &ov, &n, false)
				return n, err
			}
		}
	}
	return n, err
}
func (c *mainControlConn) Read(b []byte) (int, error) {
	n, err := mainControlOperation(c.ctx, c.handle, func(ov *windows.Overlapped, n *uint32) error { return windows.ReadFile(c.handle, b, n, ov) })
	return int(n), err
}
func (c *mainControlConn) Write(b []byte) (int, error) {
	ctx, cancel := context.WithTimeout(c.ctx, 18*time.Second)
	defer cancel()
	n, err := mainControlOperation(ctx, c.handle, func(ov *windows.Overlapped, n *uint32) error { return windows.WriteFile(c.handle, b, n, ov) })
	return int(n), err
}
func (c *mainControlConn) Close() error {
	c.cancel()
	windows.CancelIoEx(c.handle, nil)
	return windows.CloseHandle(c.handle)
}
func (p *mainBrowserPipe) args() []string { return append([]string(nil), p.argsv...) }
func (p *mainBrowserPipe) configure(cmd *exec.Cmd) error {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	for _, h := range p.handles {
		cmd.SysProcAttr.AdditionalInheritedHandles = append(cmd.SysProcAttr.AdditionalInheritedHandles, syscall.Handle(h))
	}
	return nil
}
func (p *mainBrowserPipe) childStarted() error {
	for i, h := range p.handles {
		if err := windows.CloseHandle(h); err != nil {
			return err
		}
		p.handles[i] = 0
	}
	return nil
}
func (p *mainBrowserPipe) protocol() CaptureProtocol { return p.client }
func (p *mainBrowserPipe) closeAfterOwnerExit() error {
	p.client.once.Do(func() {
		p.client.diagnostic.intentional()
		p.client.rpc.Close()
		p.client.control.Close()
		p.client.worker.Terminate()
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := p.client.worker.WaitForCleanup(ctx); err != nil {
		return errors.New("main transport cleanup uncertain")
	}
	p.rawReader.Close()
	p.rawWriter.Close()
	for i, h := range p.handles {
		if h != 0 {
			windows.CloseHandle(h)
			p.handles[i] = 0
		}
	}
	return nil
}
func (c *mainBrowserClient) read(input io.Reader) {
	defer c.rpc.Close()
	scan := bufio.NewScanner(input)
	scan.Buffer(make([]byte, 4096), 8<<20)
	hello := false
	readKind := "eof"
	for scan.Scan() {
		if !hello {
			var h struct {
				Ready  bool   `json:"ready"`
				Schema string `json:"schema"`
				Nonce  string `json:"nonce"`
			}
			if json.Unmarshal(scan.Bytes(), &h) != nil || !h.Ready || h.Schema != mainBrowserSchema || h.Nonce != c.nonce {
				readKind = "handshake_rejected"
				break
			}
			hello = true
			c.ready <- nil
			continue
		}
		if cause, found, valid := mainWorkerLifecycleFrame(scan.Bytes()); found {
			if valid {
				c.diagnostic.report(cause)
			} else {
				c.diagnostic.readEnded("frame_rejected")
			}
			continue
		}
		if len(scan.Bytes()) <= 128 && bytes.Contains(scan.Bytes(), []byte(`"rpc_received"`)) && mainWorkerObject(scan.Bytes(), "event|id") {
			var receipt struct {
				Event string `json:"event"`
				ID    int64  `json:"id"`
			}
			if json.Unmarshal(scan.Bytes(), &receipt) == nil && receipt.Event == "rpc_received" && receipt.ID > 0 {
				c.rpc.Received(receipt.ID)
			}
			continue
		}
		if id, progress, found, valid := mainBrowserProgressFrame(scan.Bytes()); found {
			if valid {
				c.rpc.Progress(id, progress)
			} else if id > 0 {
				// A known correlation can record incomplete metadata without
				// receiving the malformed bytes or changing the operation.
				c.rpc.Progress(id, nil)
			}
			continue
		}
		if !mainBrowserTerminalFrame(scan.Bytes()) {
			continue
		}
		var r struct {
			ID     int64           `json:"id"`
			OK     bool            `json:"ok"`
			Result json.RawMessage `json:"result"`
			Error  struct {
				Code       string          `json:"code"`
				Diagnostic json.RawMessage `json:"diagnostic"`
			} `json:"error"`
		}
		if json.Unmarshal(scan.Bytes(), &r) != nil || r.ID < 1 {
			readKind = "frame_rejected"
			break
		}
		reply := ownedrpc.Reply{Result: r.Result}
		if !r.OK {
			reply.Result = nil
			reply.Code = r.Error.Code
			if reply.Code == "main_ig_retry_not_dispatched" {
				var envelope struct {
					Error json.RawMessage `json:"error"`
				}
				if json.Unmarshal(scan.Bytes(), &envelope) != nil || !mainIGRetryNoDispatchError(envelope.Error) {
					reply.Code = "main_transport_rejected"
					r.Error.Diagnostic = nil
				}
			}
			if reply.Code == "" || len(reply.Code) > 1024 {
				reply.Code = "main_transport_rejected"
			}
			reply.Diagnostic = r.Error.Diagnostic
		}
		c.rpc.Deliver(r.ID, reply)
	}
	if scan.Err() != nil {
		readKind = "read_error"
	}
	c.diagnostic.readEnded(readKind)
	if !hello {
		select {
		case c.ready <- errors.New("main transport handshake rejected"):
		default:
		}
	}
	// Failure revokes callers only. Unread endpoint copies preserve Chrome.
}

// Progress frames have an exact top-level envelope. Unknown, duplicate, late,
// and malformed frames are ignored and cannot retire or replace a terminal reply.
func mainBrowserProgressFrame(raw []byte) (id int64, progress []byte, found, valid bool) {
	d := json.NewDecoder(bytes.NewReader(raw))
	token, err := d.Token()
	if err != nil || token != json.Delim('{') {
		return 0, nil, false, false
	}
	fields := make(map[string]json.RawMessage, 3)
	seen := make(map[string]bool, 3)
	malformed := false
	for d.More() {
		token, err = d.Token()
		key, ok := token.(string)
		if err != nil || !ok {
			return 0, nil, found, false
		}
		if key == "event" {
			found = true
		}
		var value json.RawMessage
		if d.Decode(&value) != nil {
			return 0, nil, found, false
		}
		if seen[key] || key != "event" && key != "id" && key != "result" {
			malformed = true
		}
		seen[key] = true
		fields[key] = value
	}
	if token, err = d.Token(); err != nil || token != json.Delim('}') {
		return 0, nil, found, false
	}
	if _, err = d.Token(); err != io.EOF {
		return 0, nil, found, false
	}
	if !found {
		return 0, nil, false, false
	}
	if malformed || len(fields) != 3 || !seen["id"] || !seen["result"] {
		return 0, nil, true, false
	}
	var event string
	if json.Unmarshal(fields["event"], &event) != nil || (event != "main_x_progress" && event != "main_ig_progress") || json.Unmarshal(fields["id"], &id) != nil || id < 1 {
		return 0, nil, true, false
	}
	progress = bytes.TrimSpace(fields["result"])
	if len(progress) == 0 || len(progress) > 512 || progress[0] != '{' {
		return 0, nil, true, false
	}
	return id, append([]byte(nil), progress...), true, true
}

// Only this exact private error can prove that an IG retry did not reach its
// owner. Ordinary errors retain their existing diagnostic format.
func mainIGRetryNoDispatchError(raw []byte) bool {
	d := json.NewDecoder(bytes.NewReader(raw))
	token, err := d.Token()
	if err != nil || token != json.Delim('{') || !d.More() {
		return false
	}
	key, err := d.Token()
	if err != nil || key != "code" {
		return false
	}
	var code string
	if d.Decode(&code) != nil || code != "main_ig_retry_not_dispatched" || d.More() {
		return false
	}
	if token, err = d.Token(); err != nil || token != json.Delim('}') {
		return false
	}
	_, err = d.Token()
	return err == io.EOF
}

func mainBrowserTerminalFrame(raw []byte) bool {
	d := json.NewDecoder(bytes.NewReader(raw))
	token, err := d.Token()
	if err != nil || token != json.Delim('{') {
		return false
	}
	fields := make(map[string]json.RawMessage, 3)
	seen := make(map[string]bool, 3)
	malformed := false
	for d.More() {
		token, err = d.Token()
		key, ok := token.(string)
		if err != nil || !ok {
			return false
		}
		var value json.RawMessage
		if d.Decode(&value) != nil {
			return false
		}
		if seen[key] || key != "id" && key != "ok" && key != "result" && key != "error" {
			malformed = true
		}
		seen[key] = true
		fields[key] = value
	}
	if token, err = d.Token(); err != nil || token != json.Delim('}') {
		return false
	}
	if _, err = d.Token(); err != io.EOF || malformed || !seen["id"] || !seen["ok"] {
		return false
	}
	var id int64
	var ok bool
	if json.Unmarshal(fields["id"], &id) != nil || id < 1 || json.Unmarshal(fields["ok"], &ok) != nil {
		return false
	}
	if ok {
		return len(fields) == 3 && seen["result"] && !seen["error"]
	}
	return len(fields) == 3 && seen["error"] && !seen["result"]
}

func (c *mainBrowserClient) request(ctx context.Context, op string, fields map[string]any) (json.RawMessage, error) {
	return c.requestWithProgress(ctx, op, fields, nil)
}
func (c *mainBrowserClient) requestWithProgress(ctx context.Context, op string, fields map[string]any, progress func([]byte)) (json.RawMessage, error) {
	r, err := c.rpc.Call(ctx, op, fields, progress)
	return mainBrowserCallResult(r, err)
}

func mainBrowserCallResult(r ownedrpc.Reply, err error) (json.RawMessage, error) {
	if err != nil {
		return nil, err
	}
	if r.Code != "" {
		clear(r.Result)
		return nil, &MainBrowserError{Code: r.Code, Diagnostic: r.Diagnostic}
	}
	return r.Result, nil
}
func (c *mainBrowserClient) requestWithIGProgress(ctx context.Context, op string, fields map[string]any, progress func([]byte)) (json.RawMessage, error) {
	r, err := c.rpc.CallWithLateProgressPrepared(ctx, op, fields, progress, func() (map[string]any, error) {
		budget := int64(30000)
		if deadline, ok := ctx.Deadline(); ok && time.Until(deadline).Milliseconds() < budget {
			budget = time.Until(deadline).Milliseconds()
		}
		if budget < 1 {
			return nil, context.DeadlineExceeded
		}
		fresh := make(map[string]any, len(fields))
		for key, value := range fields {
			fresh[key] = value
		}
		fresh["budgetMS"] = budget
		return fresh, nil
	})
	if err != nil {
		return nil, err
	}
	if r.Code != "" {
		clear(r.Result)
		return nil, &MainBrowserError{Code: r.Code, Diagnostic: r.Diagnostic}
	}
	return r.Result, nil
}
func (c *mainBrowserClient) Call(ctx context.Context, method string, params any, sessionID string) (json.RawMessage, error) {
	if params == nil {
		params = map[string]any{}
	}
	ms := int64(15000)
	if d, ok := ctx.Deadline(); ok && time.Until(d).Milliseconds() < ms {
		ms = time.Until(d).Milliseconds()
	}
	if ms < 1 {
		return nil, context.DeadlineExceeded
	}
	return c.request(ctx, "main_call", map[string]any{"method": method, "params": params, "sessionId": sessionID, "timeoutMS": ms})
}
func (c *mainBrowserClient) CallX(ctx context.Context, operation string, params map[string]any) (json.RawMessage, error) {
	fields := map[string]any{"operation": operation, "params": params}
	if operation != "daily_batch_begin" || c.observeBatch == nil {
		return c.request(ctx, "main_x", fields)
	}
	d := BatchCallDiagnostic{Started: time.Now().UTC()}
	reply, obs, err := c.rpc.CallObserved(ctx, "main_x", fields)
	d.RequestID, d.Finished = obs.ID, time.Now().UTC()
	if !obs.Written.IsZero() {
		written := obs.Written.UTC()
		d.WriteCompleted = &written
	}
	if !obs.Received.IsZero() {
		received := obs.Received.UTC()
		d.ReceiptObserved = &received
	}
	if c.worker != nil {
		d.WorkerPID = c.worker.PID()
		select {
		case <-c.worker.Closed():
			d.WorkerExitObserved = true
		default:
		}
	}
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		d.Outcome = "deadline"
	case errors.Is(err, context.Canceled):
		d.Outcome = "canceled"
	case errors.Is(err, ownedrpc.ErrClosed):
		d.Outcome = "connection_closed"
	case errors.Is(err, ownedrpc.ErrWrite):
		d.Outcome = "write_failed"
	case err != nil:
		d.Outcome = "request_failed"
	case reply.Code != "":
		d.Outcome = "reply_rejected"
		if reply.Code == "application_owner_failed" && bytes.Equal(reply.Diagnostic, []byte(`"reader_home_timeout"`)) {
			d.WorkerReason = "reader_home_timeout"
		}
	default:
		d.Outcome = "reply_received"
	}
	c.observeBatch(d)
	return mainBrowserCallResult(reply, err)
}
func (c *mainBrowserClient) CallSource(ctx context.Context, source, operation string, params map[string]any) (json.RawMessage, error) {
	if source != "instagram" {
		return nil, errors.New("main browser source rejected")
	}
	result, err := c.request(ctx, "main_source", map[string]any{"source": source, "operation": operation, "params": params})
	if err != nil {
		return nil, &mainBrowserSourceError{cause: err, diagnostic: c.diagnostic.json}
	}
	return result, nil
}
func (c *mainBrowserClient) CallXWithProgress(ctx context.Context, operation string, params map[string]any, progress func([]byte)) (json.RawMessage, error) {
	var mu sync.Mutex
	count := 0
	boundedProgress := func(raw []byte) {
		if progress == nil || len(raw) > 512 {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if count >= 32 {
			return
		}
		count++
		progress(append([]byte(nil), raw...))
	}
	return c.requestWithProgress(ctx, "main_x", map[string]any{"operation": operation, "params": params}, boundedProgress)
}
func (c *mainBrowserClient) TransportWorker() *OwnedCommand { return c.worker }

func (c *mainBrowserClient) ProbeXReaderHome(ctx context.Context) (XReaderHomeProbeResult, error) {
	var result XReaderHomeProbeResult
	raw, err := c.request(ctx, "main_x_home_probe", nil)
	if err != nil {
		return result, err
	}
	if !mainWorkerObject(raw, "outcome|cleanup|pageState|phase|polls|elapsedMS|homeSamples|accountSwitcherVisibleSamples|profileLinkVisibleSamples|timeoutSurface") || json.Unmarshal(raw, &result) != nil ||
		!member(result.TimeoutSurface, "unobserved|browser_error|other_origin|sign_in_route|other_x_page|timeline_post|sign_in_form|error|verification_prompt|sign_in_prompt|empty_state|loading_indicator|other_visible_text|graphics_only|no_recognized_content") ||
		(result.Outcome != "reader_home_timeout" && result.TimeoutSurface != "unobserved") ||
		!member(result.PageState, "unknown|home|sign_in|other_x_page|other_origin") || !member(result.Phase, "create|attach|enable|sample") ||
		!member(result.Outcome, "ready|reader_home_timeout|probe_failed") || !member(result.Cleanup, "verified|uncertain") ||
		result.HomeSamples < 0 || result.HomeSamples > result.Polls ||
		result.AccountSwitcherVisibleSamples < 0 || result.AccountSwitcherVisibleSamples > result.HomeSamples ||
		result.ProfileLinkVisibleSamples < 0 || result.ProfileLinkVisibleSamples > result.HomeSamples ||
		(result.Outcome == "ready" && (result.PageState != "home" || result.AccountSwitcherVisibleSamples == 0 || result.ProfileLinkVisibleSamples == 0)) ||
		result.Polls < 0 || result.ElapsedMS < 0 || (result.Outcome != "probe_failed" && result.Polls == 0) {
		return XReaderHomeProbeResult{}, errors.New("invalid X reader Home observation")
	}
	return result, nil
}

func (c *mainBrowserClient) DiagnoseInstagramBootstrap(ctx context.Context, nonce string) (json.RawMessage, error) {
	return instagramTraceRequest(ctx, "main_instagram_bootstrap_diagnostic", nonce, c.requestWithIGProgress, ValidateInstagramBootstrapDiagnostic)
}
func (c *mainBrowserClient) DiagnoseInstagramBootstrapCorroboration(ctx context.Context, nonce string) (json.RawMessage, error) {
	return instagramTraceRequest(ctx, "main_instagram_bootstrap_corroboration", nonce, c.requestWithIGProgress, ValidateInstagramBootstrapCorroborationDiagnostic)
}
func (c *mainBrowserClient) DiagnoseInstagramReader(ctx context.Context, nonce string) (json.RawMessage, error) {
	return instagramTraceRequest(ctx, "main_instagram_reader_diagnostic", nonce, c.requestWithIGProgress, validateInstagramDiagnosticProjection)
}
