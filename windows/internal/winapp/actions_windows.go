//go:build windows

package winapp

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/twiptalkapp-stack/svc-network/windows/internal/consent"
	"github.com/twiptalkapp-stack/svc-network/windows/internal/dashboard"
	"github.com/twiptalkapp-stack/svc-network/windows/internal/protocol"
	"github.com/twiptalkapp-stack/svc-network/windows/internal/service"
	"github.com/twiptalkapp-stack/svc-network/windows/internal/status"
)

func (w *window) applyProfile() {
	combo := w.controls[idProfile]
	idx := int(sendMessage(combo, cbGetCurSel, 0, 0))
	if idx < 0 || idx > 2 {
		idx = 0
	}
	profile := []string{"devnet", "testnet", "mainnet"}[idx]
	if profile == "mainnet" {
		messageBox(w.hwnd, "Mainnet is unavailable. It is fail-closed and cannot be selected or started from this dashboard.", "SVC Validator", mbIconError)
		w.applyModel()
		return
	}
	w.mu.Lock()
	home := w.model.Settings.DevnetHome
	w.profileDirty = false
	w.mu.Unlock()
	w.actionAsync(protocol.OpSettingsSet, map[string]string{"profile": profile, "devnet_home": home}, nil)
}

func (w *window) start() {
	v := w.currentView()
	if !v.CanStart {
		messageBox(w.hwnd, v.StartReason, "Cannot start", mbIconError)
		return
	}
	w.actionAsync(protocol.OpStart, nil, func(resp protocol.Response) {
		var s status.Snapshot
		if err := json.Unmarshal(resp.Result, &s); err == nil {
			w.mu.Lock()
			w.model.Status = &s
			w.mu.Unlock()
		}
	})
}

func (w *window) stop() {
	v := w.currentView()
	if !v.CanStop {
		messageBox(w.hwnd, "The node is not running under this service.", "Cannot stop", mbIconError)
		return
	}
	w.actionAsync(protocol.OpStop, nil, func(resp protocol.Response) {
		var s status.Snapshot
		if err := json.Unmarshal(resp.Result, &s); err == nil {
			w.mu.Lock()
			w.model.Status = &s
			w.mu.Unlock()
		}
	})
}

func (w *window) provisionDevnet() {
	v := w.currentView()
	if !v.CanProvision {
		messageBox(w.hwnd, "This data folder cannot be initialized from the dashboard. Check the profile and installer settings.", "Cannot initialize", mbIconError)
		return
	}
	text := "Initialize a disposable local devnet?\n\n" +
		"This creates new validator and allocation keys inside the administrator-protected data folder. " +
		"The keys are never displayed, exported or sent over the local pipe. The chain ID will be svc-local-gui-1 " +
		"and the tokens have no value. This cannot overwrite an existing node home."
	r := messageBox(w.hwnd, text, "Initialize local devnet", mbYesNo|mbIconQuestion)
	if r != idYes {
		return
	}
	w.actionAsync(protocol.OpProvision, map[string]string{"chain_id": "svc-local-gui-1", "moniker": "svc-gui"}, func(resp protocol.Response) {
		var summary service.ProvisionSummary
		if err := json.Unmarshal(resp.Result, &summary); err != nil {
			w.setError("The service returned an invalid initialization result: " + err.Error())
			return
		}
		w.mu.Lock()
		w.model.Logs = []string{
			"Local devnet initialized.",
			"  chain: " + summary.ChainID,
			"  validator: " + summary.ValidatorAddress,
			"  genesis sha256: " + summary.GenesisSHA256,
			"  allocation pools: " + fmt.Sprint(summary.Allocations),
			"  key files created: " + fmt.Sprint(summary.KeysCreated),
			"Keys stay in the administrator-protected data folder. Press Start to run the node.",
		}
		w.showDiagnostics = false
		w.mu.Unlock()
	})
}

func (w *window) loadLogs() {
	w.mu.Lock()
	w.showDiagnostics = false
	w.mu.Unlock()
	w.actionAsync(protocol.OpLogs, map[string]int{"tail": 200}, func(resp protocol.Response) {
		var res service.LogResult
		if err := json.Unmarshal(resp.Result, &res); err != nil {
			w.setError("Cannot read logs: " + err.Error())
			return
		}
		w.mu.Lock()
		w.model.Logs = res.Lines
		if res.Error != "" {
			w.model.Error = res.Error
		}
		w.mu.Unlock()
	})
}

func (w *window) loadDiagnostics() {
	w.mu.Lock()
	w.showDiagnostics = true
	w.mu.Unlock()
	w.actionAsync(protocol.OpDiagnostics, nil, func(resp protocol.Response) {
		var res service.DiagnosticResult
		if err := json.Unmarshal(resp.Result, &res); err != nil {
			w.setError("Cannot read diagnostics: " + err.Error())
			return
		}
		result := "FAILED"
		if res.OK {
			result = "OK"
		}
		text := fmt.Sprintf("Diagnostics: %s (exit %d)", result, res.ExitCode)
		if res.Error != "" {
			text += "\n" + res.Error
		}
		if res.Output != "" {
			text += "\n\n" + res.Output
		}
		w.mu.Lock()
		w.model.Diagnostics = text
		w.mu.Unlock()
	})
}

func (w *window) toggleConsent() {
	box := w.controls[idConsent]
	checked := sendMessage(box, bmGetCheck, 0, 0) == bstChecked
	if checked {
		r := messageBox(w.hwnd, consent.Text+"\n\nDo you consent?", "Auto-start consent", mbYesNo|mbIconQuestion)
		if r != idYes {
			sendMessage(box, bmSetCheck, 0, 0)
			return
		}
		w.actionAsync(protocol.OpConsentSet, map[string]any{
			"enabled":      true,
			"text_version": consent.TextVersion,
			"text":         consent.Text,
		}, nil)
		return
	}
	w.actionAsync(protocol.OpConsentSet, map[string]any{"enabled": false}, nil)
}

func (w *window) setError(msg string) {
	w.mu.Lock()
	w.model.Error = msg
	w.mu.Unlock()
	w.postRefresh()
}

func (w *window) actionAsync(op string, args any, handle func(protocol.Response)) {
	w.mu.Lock()
	if w.busy {
		w.mu.Unlock()
		w.setError("Please wait for the current operation to finish.")
		return
	}
	w.busy = true
	w.mu.Unlock()

	go func() {
		resp, err := w.client.call(op, args)
		ok := err == nil && resp.OK
		if err != nil {
			w.setError("Background service is not reachable: " + truncate(err.Error(), 300))
		} else if !resp.OK {
			msg := "request failed"
			if resp.Error != nil {
				msg = resp.Error.Message
			}
			w.setError(msg)
		} else {
			w.mu.Lock()
			w.model.Error = ""
			w.mu.Unlock()
			if handle != nil {
				handle(resp)
			}
		}
		w.mu.Lock()
		w.busy = false
		w.mu.Unlock()
		w.postRefresh()
		if ok {
			time.AfterFunc(500*time.Millisecond, w.refreshAsync)
		}
	}()
}

func (w *window) refreshAsync() {
	w.mu.Lock()
	if w.busy {
		w.mu.Unlock()
		return
	}
	w.busy = true
	w.mu.Unlock()

	go func() {
		var m dashboard.Model
		resp, err := w.client.call(protocol.OpStatus, nil)
		switch {
		case err != nil:
			m.Error = "Background service is not reachable. Install and start the SVC Validator service (administrator), then press Refresh. " + truncate(err.Error(), 300)
		case !resp.OK:
			if resp.Error != nil {
				m.Error = resp.Error.Message
			} else {
				m.Error = "status request failed"
			}
		default:
			var s status.Snapshot
			if err := json.Unmarshal(resp.Result, &s); err != nil {
				m.Error = "status response is invalid: " + err.Error()
			} else {
				m.Status = &s
			}
		}
		if sresp, serr := w.client.call(protocol.OpSettingsGet, nil); m.Status != nil && serr == nil && sresp.OK {
			var view service.SettingsView
			if err := json.Unmarshal(sresp.Result, &view); err == nil {
				m.Settings = dashboard.Settings{
					Profile:          view.Settings.Profile,
					DevnetHome:       view.Settings.DevnetHome,
					TestnetRoot:      view.Settings.TestnetRoot,
					Configured:       view.Configured,
					ConfigErr:        view.ConfigErr,
					ProvisionAllowed: view.Settings.ProvisionAllowed,
				}
			}
		}
		if m.Status != nil {
			if m.Settings.Profile == "" {
				m.Settings.Profile = m.Status.Profile
			}
			if m.Status.Node.State != status.NodeNotConfigured {
				m.Settings.Configured = true
			}
		}

		w.mu.Lock()
		m.Logs = w.model.Logs
		m.Diagnostics = w.model.Diagnostics
		if m.Error == "" && m.Status == nil && w.model.Error != "" {
			m.Error = w.model.Error
		}
		w.model = m
		w.busy = false
		w.mu.Unlock()
		w.postRefresh()
	}()
}

func (w *window) postRefresh() {
	if w.hwnd != 0 {
		postMessage(w.hwnd, wmAppRefresh, 0, 0)
	}
}

func (w *window) applyModel() {
	w.mu.Lock()
	m := w.model
	showDiag := w.showDiagnostics
	profileDirty := w.profileDirty
	w.mu.Unlock()
	v := dashboard.Build(m)

	setWindowText(w.labels[idSummary], v.StatusSummary)
	setWindowText(w.labels[idService], v.ServiceLine)
	setWindowText(w.labels[idNode], v.NodeLine)
	setWindowText(w.labels[idProfileL], v.ProfileLine)
	setWindowText(w.labels[idChain], v.ChainLine)
	setWindowText(w.labels[idHeight], v.HeightLine)
	setWindowText(w.labels[idSync], v.SyncLine)
	setWindowText(w.labels[idPeers], v.PeersLine)
	setWindowText(w.labels[idBlock], v.BlockTimeLine)
	setWindowText(w.labels[idValidator], v.ValidatorLine)
	setWindowText(w.labels[idSigning], v.SigningLine)
	setWindowText(w.labels[idVault], v.VaultLine)
	setWindowText(w.labels[idDisk], v.DiskLine)
	setWindowText(w.labels[idAuto], v.AutoStartLine)
	setWindowText(w.labels[idMainnet], v.MainnetLine)
	errText := v.ErrorLine
	if errText == "" && v.StartReason != "" {
		errText = "Note: " + v.StartReason
	}
	setWindowText(w.labels[idError], errText)

	enableWindow(w.controls[idStart], v.CanStart)
	enableWindow(w.controls[idStop], v.CanStop)
	enableWindow(w.controls[idApply], v.CanConfigure)
	enableWindow(w.controls[idProfile], v.CanConfigure)
	enableWindow(w.controls[idProvision], v.CanProvision)
	reachable := m.Status != nil
	enableWindow(w.controls[idLogs], reachable)
	enableWindow(w.controls[idDiag], reachable)
	enableWindow(w.controls[idConsent], reachable)

	profile := m.Settings.Profile
	if profile == "" && m.Status != nil {
		profile = m.Status.Profile
	}
	if !profileDirty {
		idx := 0
		switch profile {
		case "testnet":
			idx = 1
		case "mainnet":
			idx = 2
		}
		sendMessage(w.controls[idProfile], cbSetCurSel, uintptr(idx), 0)
	}

	consentChecked := uintptr(0)
	if m.Status != nil && m.Status.AutoStart.ConsentRecorded {
		consentChecked = bstChecked
	}
	sendMessage(w.controls[idConsent], bmSetCheck, consentChecked, 0)

	text := v.LogText
	if showDiag && v.DiagnosticsText != "" {
		text = v.DiagnosticsText
	}
	if text == "" {
		text = "No log lines loaded."
	}
	text = truncate(text, 256<<10)
	setWindowText(w.controls[idLogEdit], text)
	sendMessage(w.controls[idLogEdit], emSetSel, 0, ^uintptr(0))
}
