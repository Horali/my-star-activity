package main

// A small Discord RPC client over the local named pipe (the same protocol as @xhayper/discord-rpc).
// Each frame is: op (uint32 LE), length (uint32 LE), JSON.
// All reads and writes happen on one goroutine at a time: a Windows pipe opened without overlapped I/O
// blocks a write while a read waits, so there is no background reader.

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"
)

const (
	opHandshake = 0
	opFrame     = 1
	opClose     = 2
	opPing      = 3
	opPong      = 4
)

type rpcConn struct {
	f      *os.File
	userID string
}

func nonce() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// connectRPC opens the first Discord pipe that answers and does the handshake.
func connectRPC(clientID string) (*rpcConn, error) {
	var lastErr error = errors.New("Discord is not open")
	for i := 0; i < 10; i++ {
		f, err := os.OpenFile(fmt.Sprintf(`\\.\pipe\discord-ipc-%d`, i), os.O_RDWR, 0)
		if err != nil {
			continue
		}
		c := &rpcConn{f: f}
		ready, err := c.call(opHandshake, map[string]any{"v": 1, "client_id": clientID}, "")
		if err != nil {
			f.Close()
			lastErr = err
			continue
		}
		var r struct {
			Evt  string `json:"evt"`
			Data struct {
				User struct {
					ID string `json:"id"`
				} `json:"user"`
			} `json:"data"`
		}
		if json.Unmarshal(ready, &r) != nil || r.Evt != "READY" || r.Data.User.ID == "" {
			f.Close()
			lastErr = fmt.Errorf("unexpected handshake answer: %.200s", ready)
			continue
		}
		c.userID = r.Data.User.ID
		return c, nil
	}
	return nil, lastErr
}

func (c *rpcConn) write(op uint32, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	buf := make([]byte, 8+len(data))
	binary.LittleEndian.PutUint32(buf[0:], op)
	binary.LittleEndian.PutUint32(buf[4:], uint32(len(data)))
	copy(buf[8:], data)
	_, err = c.f.Write(buf)
	return err
}

func (c *rpcConn) read() (uint32, []byte, error) {
	head := make([]byte, 8)
	if _, err := io.ReadFull(c.f, head); err != nil {
		return 0, nil, err
	}
	op := binary.LittleEndian.Uint32(head[0:])
	n := binary.LittleEndian.Uint32(head[4:])
	if n > 1<<20 {
		return 0, nil, fmt.Errorf("frame too big (%d bytes)", n)
	}
	body := make([]byte, n)
	if _, err := io.ReadFull(c.f, body); err != nil {
		return 0, nil, err
	}
	return op, body, nil
}

// call sends one frame and waits for the matching answer. want = the nonce to wait for ("" = the next frame).
// A hung Discord must not freeze the program, so the wait has a time limit.
func (c *rpcConn) call(op uint32, payload any, want string) ([]byte, error) {
	type result struct {
		body []byte
		err  error
	}
	done := make(chan result, 1)
	go func() {
		if err := c.write(op, payload); err != nil {
			done <- result{nil, err}
			return
		}
		for {
			gotOp, body, err := c.read()
			if err != nil {
				done <- result{nil, err}
				return
			}
			switch gotOp {
			case opClose:
				done <- result{nil, fmt.Errorf("Discord closed the link: %.200s", body)}
				return
			case opPing:
				c.write(opPong, json.RawMessage(body))
				continue
			}
			if op == opPing && gotOp == opPong {
				done <- result{body, nil}
				return
			}
			if want == "" {
				done <- result{body, nil}
				return
			}
			var r struct {
				Nonce string `json:"nonce"`
			}
			if json.Unmarshal(body, &r) == nil && r.Nonce == want {
				done <- result{body, nil}
				return
			}
		}
	}()
	select {
	case r := <-done:
		return r.body, r.err
	case <-time.After(10 * time.Second):
		return nil, errors.New("Discord did not answer in 10 seconds")
	}
}

// command runs one RPC command and returns an error when Discord answers with evt ERROR.
func (c *rpcConn) command(cmd string, args map[string]any) error {
	n := nonce()
	body, err := c.call(opFrame, map[string]any{"cmd": cmd, "args": args, "nonce": n}, n)
	if err != nil {
		return err
	}
	var r struct {
		Evt  string `json:"evt"`
		Data struct {
			Message string `json:"message"`
		} `json:"data"`
	}
	if json.Unmarshal(body, &r) == nil && r.Evt == "ERROR" {
		return fmt.Errorf("Discord refused %s: %s", cmd, r.Data.Message)
	}
	return nil
}

func (c *rpcConn) setActivity(activity map[string]any) error {
	return c.command("SET_ACTIVITY", map[string]any{"pid": os.Getpid(), "activity": activity})
}

func (c *rpcConn) clearActivity() error {
	return c.command("SET_ACTIVITY", map[string]any{"pid": os.Getpid()})
}

// alive checks the link with a ping. After a Discord reload the old pipe is dead.
func (c *rpcConn) alive() bool {
	_, err := c.call(opPing, nonce(), "")
	return err == nil
}

func (c *rpcConn) close() {
	c.f.Close()
}
