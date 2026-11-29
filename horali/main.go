// Horali.exe: shows "Playing with Horali" on the friend's Discord profile, with Horali's live avatar.
// The friend turns it on and off with Horaya's /horali command. See README.md in this folder.
//
// First run (from any folder): copy to %LOCALAPPDATA%\Horali, start at login, show "ready", quit.
// From the install folder: run hidden. Every 15 seconds ask Horaya GET /horali/<id> and show or hide the card.
// Horali.exe --uninstall: stop the running copy, remove the Run entry and the folder.
// go run . --dry <discord id>: print the card for that ID (no install, no Discord).
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Set at build time with -ldflags "-X main.clientID=..." (see build.mjs). They are not secrets.
var (
	clientID  = ""
	horayaURL = ""
	horaliKey = ""
	onlyUser  = "" // the one Discord account that may show the card (empty: any account Horaya allows)
)

const (
	horaliID   = "371275541862678528" // the profile on the card
	lockAddr   = "127.0.0.1:47322"    // My Star uses 47321, so both can run on one PC
	tick       = 15 * time.Second
	logMax     = 1 << 20
	readyText  = "Horali is ready.\n\nUse /horali power:on in Horaya to show the card.\nIt starts by itself when you log in to Windows."
	removeText = "Horali is removed."
)

var profileURL = "https://discord.com/users/" + horaliID

func installDir() string {
	return filepath.Join(os.Getenv("LOCALAPPDATA"), "Horali")
}

func setupLog() {
	dir := installDir()
	os.MkdirAll(dir, 0o755)
	path := filepath.Join(dir, "horali.log")
	if st, err := os.Stat(path); err == nil && st.Size() > logMax {
		os.Rename(path, path+".old")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err == nil {
		log.SetOutput(f)
	}
}

// ---- Horaya ----

type profile struct {
	DisplayName string `json:"displayName"`
	Username    string `json:"username"`
	Avatar      string `json:"avatar"`
}

type horayaState struct {
	On      bool    `json:"on"`
	Rev     int     `json:"rev"`
	Status  string  `json:"status"`
	Profile profile `json:"profile"`
}

var httpClient = &http.Client{Timeout: 10 * time.Second}

// errRefused: Horaya does not serve this account (not in HORALI_USERS). The card must go off, not stay as it was.
var errRefused = errors.New("Horaya does not serve this account")

func askHoraya(userID string) (*horayaState, error) {
	req, err := http.NewRequest("GET", strings.TrimRight(horayaURL, "/")+"/horali/"+userID, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Horali-Key", horaliKey)
	res, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode == 404 {
		return nil, errRefused
	}
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("Horaya answered %d", res.StatusCode)
	}
	var s horayaState
	if err := json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&s); err != nil {
		return nil, err
	}
	return &s, nil
}

var startedAt = time.Now().UnixMilli()

func buildActivity(s *horayaState) map[string]any {
	p := s.Profile
	a := map[string]any{
		"type":        0, // "Playing" -> the card reads "Playing with Horali" (the app name)
		"details":     p.DisplayName,
		"details_url": profileURL,
		"assets": map[string]any{
			"large_image": p.Avatar,
			"large_text":  "@" + p.Username,
			"large_url":   profileURL,
		},
		"timestamps": map[string]any{"start": startedAt},
		"buttons": []map[string]string{{
			"label": truncate("View "+p.Username+"'s profile", 32),
			"url":   profileURL,
		}},
	}
	if s.Status != "" {
		a["state"] = s.Status
		a["state_url"] = profileURL
	}
	return a
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}

// ---- install, uninstall, single copy ----

// stopRunningCopy asks a running Horali to quit and waits until its lock port is free.
func stopRunningCopy() {
	c, err := net.DialTimeout("tcp", lockAddr, time.Second)
	if err != nil {
		return
	}
	c.Write([]byte("quit\n"))
	c.Close()
	for i := 0; i < 30; i++ {
		time.Sleep(100 * time.Millisecond)
		if l, err := net.Listen("tcp", lockAddr); err == nil {
			l.Close()
			time.Sleep(300 * time.Millisecond) // let the process end and free its .exe
			return
		}
	}
}

func install(self string) error {
	dir := installDir()
	target := filepath.Join(dir, "Horali.exe")
	stopRunningCopy() // an older copy may run; this also makes updates work
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := copyFile(self, target); err != nil {
		return err
	}
	if err := setRunEntry(`"` + target + `"`); err != nil {
		return err
	}
	return exec.Command(target).Start()
}

func copyFile(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := to + ".new"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, to)
}

func uninstall() error {
	stopRunningCopy()
	if err := removeRunEntry(); err != nil {
		return err
	}
	messageBox(removeText, mbIconInfo) // before the delete: this .exe must end first
	// This .exe may be the one in the folder, so a short hidden cmd deletes the folder after we quit.
	cmd := exec.Command("cmd.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		// A raw command line: Go's own quoting uses \" and cmd.exe does not read that.
		CmdLine:       `cmd.exe /c ping -n 3 127.0.0.1 >nul & rmdir /s /q "` + installDir() + `"`,
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}
	return cmd.Start()
}

// lock makes sure only one copy runs. A "quit" line on the port stops this copy.
func lock() bool {
	l, err := net.Listen("tcp", lockAddr)
	if err != nil {
		return false
	}
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			line, _ := bufio.NewReader(io.LimitReader(c, 64)).ReadString('\n')
			c.Close()
			if strings.TrimSpace(line) == "quit" {
				log.Print("Asked to quit.")
				mu.Lock()
				clearOnExit()
				os.Exit(0)
			}
		}
	}()
	return true
}

// ---- the card loop ----

var (
	mu          sync.Mutex // step() and "quit" both use the link
	rpc         *rpcConn
	shown       bool
	lastSent    string
	lastRev     = -1
	wantOn      bool
	lastState   *horayaState
	lastConnErr string
	lastUser    string // the Discord account of the last link
)

func clearOnExit() {
	if rpc != nil && shown {
		rpc.clearActivity()
	}
}

func dropLink(why error) {
	log.Printf("Link to Discord lost (%v). Connecting again...", why)
	if rpc != nil {
		rpc.close()
	}
	rpc = nil
	shown = false
}

func step() {
	if rpc == nil {
		c, err := connectRPC(clientID)
		if err != nil {
			if err.Error() != lastConnErr { // log each new reason one time, not every 15 seconds
				log.Printf("Cannot connect to Discord yet: %v", err)
				lastConnErr = err.Error()
			}
			return // try again next tick
		}
		lastConnErr = ""
		rpc = c
		shown = false
		log.Printf("Connected to Discord as user %s.", c.userID)
		if c.userID != lastUser {
			// Another account logged in (Discord closes the link on an account change).
			// Forget the old account's state, so its card never shows on this account.
			lastUser, wantOn, lastState, lastSent, lastRev = c.userID, false, nil, "", -1
		}
	} else if !rpc.alive() {
		dropLink(errors.New("no answer to ping"))
		return
	}

	if onlyUser != "" && rpc.userID != onlyUser {
		if wantOn || lastState != nil {
			log.Printf("User %s is not the Horali account. Card off.", rpc.userID)
		}
		wantOn, lastState = false, nil
	} else if s, err := askHoraya(rpc.userID); errors.Is(err, errRefused) {
		if wantOn || lastState != nil {
			log.Printf("Horaya does not serve user %s. Card off.", rpc.userID)
		}
		wantOn, lastState = false, nil
	} else if err != nil {
		log.Printf("Could not ask Horaya, keeping the card %s: %v", onOff(wantOn), err)
	} else {
		if s.On != wantOn {
			log.Printf("Horaya says %s.", onOff(s.On))
		}
		wantOn = s.On
		lastState = s
	}

	if wantOn && lastState != nil {
		activity := buildActivity(lastState)
		key, _ := json.Marshal(activity)
		// Send only on a change: a re-send makes Discord reload the image, and the GIF can stop.
		if !shown || string(key) != lastSent || lastState.Rev != lastRev {
			if err := rpc.setActivity(activity); err != nil {
				dropLink(err)
				return
			}
			shown, lastSent, lastRev = true, string(key), lastState.Rev
			log.Print("Card on.")
		}
	} else if shown {
		if err := rpc.clearActivity(); err != nil {
			dropLink(err)
			return
		}
		shown = false
		log.Print("Card off.")
	}
}

func onOff(b bool) string {
	if b {
		return "on"
	}
	return "off"
}

func main() {
	args := os.Args[1:]
	if len(args) >= 2 && args[0] == "--dry" {
		s, err := askHoraya(args[1])
		if err != nil {
			fmt.Println("Horaya error:", err)
			os.Exit(1)
		}
		out, _ := json.MarshalIndent(map[string]any{"on": s.On, "rev": s.Rev, "activity": buildActivity(s)}, "", "  ")
		fmt.Println(string(out))
		return
	}
	if clientID == "" || horayaURL == "" {
		messageBox("This copy of Horali was built without its settings. Ask for a new Horali.exe.", mbIconError)
		os.Exit(1)
	}
	if len(args) >= 1 && args[0] == "--uninstall" {
		if err := uninstall(); err != nil {
			messageBox("Could not remove Horali: "+err.Error(), mbIconError)
			os.Exit(1)
		}
		return
	}

	self, _ := os.Executable()
	inPlace := strings.EqualFold(filepath.Dir(self), installDir())
	if !inPlace {
		if err := install(self); err != nil {
			messageBox("Could not set up Horali: "+err.Error(), mbIconError)
			os.Exit(1)
		}
		messageBox(readyText, mbIconInfo)
		return
	}

	setupLog()
	if !lock() {
		return // another copy runs already
	}
	log.Printf("Horali started (pid %d).", os.Getpid())
	for {
		mu.Lock()
		step()
		mu.Unlock()
		time.Sleep(tick)
	}
}
