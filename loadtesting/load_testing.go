package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
)

const (
	baseURL    = "http://localhost:8080"
	rps        = "10"
	n          = "1000"
	c          = "10"
	dummyEmail = "hey_load_tester_user@test.com"
	dummyPass  = "dummyloadtestpass"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Printf("Usage: %s <room_id> <date>\n", os.Args[0])
		return
	}
	room := strings.TrimSpace(os.Args[1])
	date := strings.TrimSpace(os.Args[2])
	if room == "" || date == "" {
		fmt.Println("room_id and date must not be empty")
		return
	}

	token := ensureDummyUserAndGetToken(dummyEmail, dummyPass)
	if token == "" {
		_, _ = fmt.Fprintln(os.Stderr, "[FATAL] Could not login dummy user, exiting.")
		return
	}
	authHeader := "Authorization: Bearer " + token

	url := fmt.Sprintf("%s/rooms/%s/slots/list?date=%s", baseURL, room, date)
	fmt.Printf("Running hey on %s\n", url)
	cmd := exec.Command("hey",
		"-n", n,
		"-c", c,
		"-q", rps,
		"-m", "GET",
		"-H", authHeader,
		url)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "hey failed on %s: %v\n", url, err)
	}
}

func ensureDummyUserAndGetToken(email, password string) string {
	regReq := map[string]any{
		"email":    email,
		"password": password,
		"role":     "user",
	}
	data, _ := json.Marshal(regReq)
	req, err := http.NewRequest("POST", baseURL+"/register", bytes.NewReader(data))
	if err == nil {
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			_ = resp.Body.Close()
		}
	}
	loginReq := map[string]any{
		"email":    email,
		"password": password,
	}
	loginData, _ := json.Marshal(loginReq)
	req, err = http.NewRequest("POST", baseURL+"/login", bytes.NewReader(loginData))
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Login: request error: %v\n", err)
		return ""
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Login: http request failed: %v\n", err)
		return ""
	}
	defer func() {
		_ = resp.Body.Close()
	}()
	if resp.StatusCode != 200 {
		b, _ := io.ReadAll(resp.Body)
		_, _ = fmt.Fprintf(os.Stderr, "Login: bad status %d. Body: %s\n", resp.StatusCode, string(b))
		return ""
	}
	var loginResp struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&loginResp); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Login: decode failed: %v\n", err)
		return ""
	}
	return strings.TrimSpace(loginResp.Token)
}
