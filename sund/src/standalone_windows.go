package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var engineJob windows.Handle
var engineDone chan error
var enginePath string

func engineStart() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	bin := filepath.Join(filepath.Dir(exe), "engine", "transmission-daemon.exe")
	if _, err = os.Stat(bin); err != nil {
		return errors.New("Sunds motor saknas. Packa upp hela ZIP-filen inklusive mappen engine.")
	}
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	enginePath = filepath.Join(root, "Motor")
	if err = os.MkdirAll(enginePath, 0700); err != nil {
		return err
	}
	settings := filepath.Join(enginePath, "settings.json")
	// Keep the engine identity outside the old Transmission connection settings.
	if d.EngineKey == "" {
		d.EngineKey = token()
		d.Previous = nil
		for _, j := range d.Jobs {
			if j.State == "Väntar" || j.State == "Packar upp" {
				j.State = "Granskad"
				j.Note = "Tidigare kö i extern Transmission"
			}
		}
	}
	d.Config.User, d.Config.Password = "sund-local", d.EngineKey
	socket, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	d.Config.Port = socket.Addr().(*net.TCPAddr).Port
	socket.Close()
	if err = save(); err != nil {
		return err
	}
	if _, err = os.Stat(settings); os.IsNotExist(err) {
		b, _ := json.Marshal(M{"rpc-password": d.EngineKey, "rpc-username": "sund-local", "rpc-authentication-required": true, "rpc-bind-address": "127.0.0.1", "rpc-whitelist": "127.0.0.1", "rpc-whitelist-enabled": true, "rpc-enabled": true, "port-forwarding-enabled": false})
		if err = os.WriteFile(settings+".tmp", b, 0600); err != nil {
			return err
		}
		if err = os.Rename(settings+".tmp", settings); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	target := d.Config.Base
	if target == "" || servicePath(target) || !filepath.IsAbs(target) {
		if asService {
			target = filepath.Join(root, "Downloads")
		} else {
			home, e := os.UserHomeDir()
			if e != nil {
				return e
			}
			target = filepath.Join(home, "Downloads", "Sund")
		}
		if err = os.MkdirAll(target, 0700); err != nil {
			return err
		}
	}
	// No fallback to a system installation or a previously configured RPC endpoint.
	// Transmission 4.1.5 may format raw v2 piece roots as UTF-8 in
	// tr_logAddWarn. TR_LOG_ERROR skips the formatting itself (log.h).
	// Also applies to magnets and previously saved torrents at startup.
	cmd := exec.Command(bin, "-f", "--log-level=error", "-g", enginePath, "-p", strconv.Itoa(d.Config.Port), "-r", "127.0.0.1", "-t", "-u", "sund-local", "-w", target, "-P", "51423", "-M")
	cmd.Dir = filepath.Dir(bin)
	cmd.Stderr = os.Stderr
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return err
	}
	defer func() {
		if engineJob == 0 {
			windows.CloseHandle(job)
		}
	}()
	var info windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err = windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
		return err
	}
	if err = cmd.Start(); err != nil {
		return err
	}
	h, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(cmd.Process.Pid))
	if err == nil {
		err = windows.AssignProcessToJobObject(job, h)
		windows.CloseHandle(h)
	}
	if err != nil {
		cmd.Process.Kill()
		cmd.Wait()
		return err
	}
	engineJob = job
	done := make(chan error, 1)
	engineDone = done
	go func() { done <- cmd.Wait(); close(done) }()
	var last error
	for n := 0; n < 100; n++ {
		select {
		case e := <-done:
			engineClose(false)
			return fmt.Errorf("Sunds motor avslutades vid start (%v)", e)
		case <-time.After(100 * time.Millisecond):
		}
		var state M
		state, last = rpc("session-get", M{})
		if last != nil {
			continue
		}
		path, _ := state["config-dir"].(string)
		if !sameDir(path, enginePath) {
			engineClose(false)
			return errors.New("Motorn svarade med fel datamapp")
		}
		sessionPaths(state)
		return nil
	}
	engineClose(false)
	return fmt.Errorf("Sunds motor svarar inte: %v", last)
}
func engineClose(graceful bool) {
	if engineJob == 0 {
		return
	}
	if graceful {
		_, _ = rpc("session-close", M{})
		select {
		case <-engineDone:
		case <-time.After(10 * time.Second):
		}
	}
	windows.CloseHandle(engineJob)
	engineJob = 0
}

// Exercise only a disposable profile. No system Transmission installation is used.
func engineSmoke() error {
	root, err := os.MkdirTemp("", "Sund test ")
	if err != nil {
		return err
	}
	defer os.RemoveAll(root)
	old, _ := os.Getwd()
	if err = os.Chdir(root); err != nil {
		return err
	}
	defer os.Chdir(old)
	d.Config.Base = root
	if err = engineStart(); err != nil {
		return err
	}
	defer engineClose(true)
	data := []byte("d4:infod6:lengthi1e4:name4:test12:piece lengthi16384e6:pieces20:12345678901234567890ee")
	if _, err = rpc("torrent-add", M{"metainfo": data, "paused": true}); err != nil {
		return err
	}
	time.Sleep(2 * time.Second)
	engineClose(true)
	sid = ""
	if err = readData(); err != nil {
		return err
	}
	if err = engineStart(); err != nil {
		return err
	}
	rows, err := readRows(d.Config, &sid, true)
	if err != nil {
		return err
	}
	if len(rows) != 1 || rows[0].Name != "test" || rows[0].Status != 0 || !sameDir(rows[0].DownloadDir, root) {
		return fmt.Errorf("unexpected queue after restart: %+v", rows)
	}
	return nil
}
