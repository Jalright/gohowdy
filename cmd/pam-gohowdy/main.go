package main

/*
#include <stdlib.h>
#include <security/pam_appl.h>

extern int pam_get_user(const pam_handle_t *pamh, const char **user, const char *prompt);
extern int pam_get_item(const pam_handle_t *pamh, int item_type, const void **item);

// Helper to call the pam_conv function pointer
static int pam_conv_send_msg(struct pam_conv *conv, int style, const char *msg) {
    const struct pam_message pmsg = { .msg_style = style, .msg = msg };
    const struct pam_message *ppmsg = &pmsg;
    struct pam_response *resp = NULL;
    int ret = conv->conv(1, &ppmsg, &resp, conv->appdata_ptr);
    if (resp) {
        free(resp->resp);
        free(resp);
    }
    return ret;
}
*/
// #cgo LDFLAGS: -lpam
import "C"

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unsafe"

	"github.com/jalright/gohowdy/internal/config"
	"github.com/jalright/gohowdy/internal/enter"
	"github.com/jalright/gohowdy/internal/paths"
)

//export pam_sm_authenticate
func pam_sm_authenticate(pamh *C.pam_handle_t, flags C.int, argc C.int, argv **C.char) C.int {
	return C.int(identify(pamh, true))
}

//export pam_sm_setcred
func pam_sm_setcred(pamh *C.pam_handle_t, flags C.int, argc C.int, argv **C.char) C.int {
	return PAM_IGNORE
}

//export pam_sm_acct_mgmt
func pam_sm_acct_mgmt(pamh *C.pam_handle_t, flags C.int, argc C.int, argv **C.char) C.int {
	return PAM_IGNORE
}

//export pam_sm_open_session
func pam_sm_open_session(pamh *C.pam_handle_t, flags C.int, argc C.int, argv **C.char) C.int {
	return PAM_IGNORE
}

//export pam_sm_close_session
func pam_sm_close_session(pamh *C.pam_handle_t, flags C.int, argc C.int, argv **C.char) C.int {
	return PAM_IGNORE
}

//export pam_sm_chauthtok
func pam_sm_chauthtok(pamh *C.pam_handle_t, flags C.int, argc C.int, argv **C.char) C.int {
	return PAM_IGNORE
}

func main() {}

func identify(pamh *C.pam_handle_t, askAuthTok bool) int {
	username := getUsername(pamh)
	if username == "" {
		syslog("Failed to get username")
		return PAM_AUTH_ERR
	}

	cfg, err := config.Load(paths.ConfigFilePath())
	if err != nil {
		syslog("Failed to parse config: %v", err)
		return PAM_SYSTEM_ERR
	}

	if cfg.Core.Disabled {
		syslog("Skipped authentication, Howdy is disabled")
		return PAM_AUTHINFO_UNAVAIL
	}

	if cfg.Core.AbortIfSSH {
		if checkSSH() {
			syslog("Skipped authentication, SSH session detected")
			return PAM_AUTHINFO_UNAVAIL
		}
	}

	if cfg.Core.AbortIfLidClosed {
		if isLidClosed() {
			syslog("Skipped authentication, closed lid detected")
			return PAM_AUTHINFO_UNAVAIL
		}
	}

	modelPath := paths.UserModelPath(username)
	if _, err := os.Stat(modelPath); os.IsNotExist(err) {
		syslog("No face model for user %s", username)
		return PAM_AUTHINFO_UNAVAIL
	}

	if cfg.Core.DetectionNotice {
		sendMessage(pamh, PAM_TEXT_INFO, "Attempting facial authentication")
	}

	workaround := cfg.Core.Workaround

	type authResult struct {
		status int
	}

	authCh := make(chan authResult, 1)

	go func() {
		cmd := exec.Command("/usr/lib/gohowdy/gohowdy-auth", username)
		cmd.Stdout = os.Stderr
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				authCh <- authResult{status: exitErr.ExitCode()}
			} else {
				authCh <- authResult{status: 12}
			}
		} else {
			authCh <- authResult{status: 0}
		}
	}()

	var gohowdyResult int

	if askAuthTok && workaround != "off" {
		select {
		case result := <-authCh:
			gohowdyResult = result.status
			if gohowdyResult == 0 {
				sendMessage(pamh, PAM_TEXT_INFO, fmt.Sprintf("Identified face as %s", username))
				syslog("Login approved")
				if workaround == "input" {
					sendEnterPress(pamh)
				}
				return PAM_SUCCESS
			}
		default:
		}
		return PAM_IGNORE
	}

	result := <-authCh
	gohowdyResult = result.status

	if gohowdyResult != 0 {
		return gohowdyError(pamh, gohowdyResult)
	}

	sendMessage(pamh, PAM_TEXT_INFO, fmt.Sprintf("Identified face as %s", username))
	syslog("Login approved")
	return PAM_SUCCESS
}

func gohowdyError(pamh *C.pam_handle_t, status int) int {
	switch status {
	case 11:
		sendMessage(pamh, PAM_ERROR_MSG, "Failure, timeout reached")
		syslog("Failure, timeout reached")
	case 13:
		sendMessage(pamh, PAM_ERROR_MSG, "Face detection image too dark")
		syslog("Failure, image too dark")
	case 14:
		syslog("Failure, not possible to open camera at configured path")
	default:
		msg := fmt.Sprintf("Face authentication failed (%d)", status)
		sendMessage(pamh, PAM_ERROR_MSG, msg)
		syslog("Failure, error %d", status)
	}
	return PAM_AUTH_ERR
}

func getUsername(pamh *C.pam_handle_t) string {
	var user *C.char
	res := C.pam_get_user(pamh, &user, nil)
	if res != C.PAM_SUCCESS || user == nil {
		return ""
	}
	return C.GoString(user)
}

func sendMessage(pamh *C.pam_handle_t, msgStyle int, msg string) {
	cmsg := C.CString(msg)
	defer C.free(unsafe.Pointer(cmsg))

	var item unsafe.Pointer
	res := C.pam_get_item(pamh, 26, &item)
	if res != C.PAM_SUCCESS || item == nil {
		return
	}
	conv := (*C.struct_pam_conv)(item)
	if conv.conv == nil {
		return
	}

	C.pam_conv_send_msg(conv, C.int(msgStyle), cmsg)
}

func checkSSH() bool {
	for _, env := range []string{"SSH_CONNECTION", "SSH_CLIENT", "SSH_TTY", "SSHD_OPTS"} {
		if os.Getenv(env) != "" {
			return true
		}
	}
	return false
}

func isLidClosed() bool {
	matches, err := filepath.Glob("/proc/acpi/button/lid/*/state")
	if err != nil {
		return false
	}
	for _, m := range matches {
		data, err := os.ReadFile(m)
		if err != nil {
			continue
		}
		if strings.Contains(string(data), "closed") {
			return true
		}
	}
	return false
}

func sendEnterPress(pamh *C.pam_handle_t) {
	if err := enter.SendEnterPress(); err != nil {
		syslog("Failed to send enter press: %v", err)
	}
}

func syslog(msg string, args ...interface{}) {
	if len(args) > 0 {
		msg = fmt.Sprintf(msg, args...)
	}
	fmt.Fprintf(os.Stderr, "pam_gohowdy: %s\n", msg)
}

const (
	PAM_SUCCESS          = 0
	PAM_IGNORE           = 25
	PAM_AUTH_ERR         = 7
	PAM_SYSTEM_ERR       = 4
	PAM_AUTHINFO_UNAVAIL = 9
	PAM_ERROR_MSG        = 3
	PAM_TEXT_INFO        = 2
)
