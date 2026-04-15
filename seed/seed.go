package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const (
	baseURL    = "http://localhost:8080"
	roomCount  = 50
	datesCount = 14
	userCount  = 100
	adminPass  = "seedadminpass"
	userPass   = "userpass"
)

var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

func uniqEmail(prefix string) string {
	return prefix + strconv.FormatInt(time.Now().UnixNano(), 36) + strconv.Itoa(rng.Intn(10000)) + "@test.com"
}

func post(url string, body any, token string, wantStatus int, respData any, contextMsg string) (ok bool) {
	data, _ := json.Marshal(body)
	req, err := http.NewRequest("POST", url, bytes.NewReader(data))
	if err != nil {
		fmt.Printf("[ERROR] %s: request error: %v\n", contextMsg, err)
		return false
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Printf("[ERROR] %s: http request failed: %v\n", contextMsg, err)
		return false
	}
	defer func() {
		_ = resp.Body.Close()
	}()
	if resp.StatusCode != wantStatus {
		b, _ := io.ReadAll(resp.Body)
		fmt.Printf("[ERROR] %s: POST %s: status %d, want %d. Body: %s\n", contextMsg, url, resp.StatusCode, wantStatus, string(b))
		return false
	}
	if respData != nil {
		if err := json.NewDecoder(resp.Body).Decode(respData); err != nil {
			fmt.Printf("[ERROR] %s: failed to decode json response: %v\n", contextMsg, err)
			return false
		}
	}
	return true
}

func get(url string, token string, wantStatus int, respData any, contextMsg string) (ok bool) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Printf("[ERROR] %s: request error: %v\n", contextMsg, err)
		return false
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Printf("[ERROR] %s: http request failed: %v\n", contextMsg, err)
		return false
	}
	defer func() {
		_ = resp.Body.Close()
	}()
	if resp.StatusCode != wantStatus {
		b, _ := io.ReadAll(resp.Body)
		fmt.Printf("[ERROR] %s: GET %s: status %d, want %d. Body: %s\n", contextMsg, url, resp.StatusCode, wantStatus, string(b))
		return false
	}
	if respData != nil {
		if err := json.NewDecoder(resp.Body).Decode(respData); err != nil {
			fmt.Printf("[ERROR] %s: failed to decode json response: %v\n", contextMsg, err)
			return false
		}
	}
	return true
}

func saveLines(fName string, lines []string) {
	f, err := os.Create(fName)
	if err != nil {
		fmt.Printf("[ERROR] saveLines: %v\n", err)
		return
	}
	defer func() {
		_ = f.Close()
	}()
	for _, l := range lines {
		_, _ = fmt.Fprintln(f, l)
	}
}

func main() {
	outDir := "."
	if len(os.Args) > 1 && os.Args[1] != "" {
		outDir = os.Args[1]
	}
	if _, err := os.Stat(outDir); os.IsNotExist(err) {
		if err := os.MkdirAll(outDir, 0755); err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "[FATAL] Cannot create output directory: %v\n", err)
			return
		}
	}

	roomsOut := filepath.Join(outDir, "rooms.txt")
	datesOut := filepath.Join(outDir, "dates.txt")
	usersOut := filepath.Join(outDir, "users.txt")
	adminOut := filepath.Join(outDir, "admin.txt")

	adminEmail := uniqEmail("admin_seed_")
	saveLines(adminOut, []string{adminEmail})

	ok := post(baseURL+"/register", map[string]any{
		"email":    adminEmail,
		"password": adminPass,
		"role":     "admin",
	}, "", 201, nil, "register admin")
	if !ok {
		fmt.Println("[WARN] Could not register admin (perhaps already exists). Trying login.")
	}
	var loginResp struct{ Token string }
	if !post(baseURL+"/login", map[string]any{
		"email":    adminEmail,
		"password": adminPass,
	}, "", 200, &loginResp, "login admin") {
		fmt.Printf("[FATAL] Cannot login admin. Exiting.\n")
		return
	}
	adminToken := loginResp.Token
	fmt.Printf("Admin email: %s\n", adminEmail)

	var roomIDs []string
	for i := 0; i < roomCount; i++ {
		createRoom := map[string]any{
			"name":        fmt.Sprintf("SEED_ROOM_%02d", i+1),
			"description": "Seeded for tests",
			"capacity":    4 + rng.Intn(8),
		}
		var roomResp struct {
			Room struct {
				ID string `json:"id"`
			} `json:"room"`
		}
		if !post(baseURL+"/rooms/create", createRoom, adminToken, 201, &roomResp, fmt.Sprintf("create room %d", i+1)) {
			continue
		}
		roomID := roomResp.Room.ID
		roomIDs = append(roomIDs, roomID)
		fmt.Printf("Room %d: %s\n", i+1, roomID)

		schedule := map[string]any{
			"roomId":     roomID,
			"daysOfWeek": []int{1, 2, 3, 4, 5, 6, 7},
			"startTime":  "09:00",
			"endTime":    "19:00",
		}
		url := fmt.Sprintf("%s/rooms/%s/schedule/create", baseURL, roomID)
		if !post(url, schedule, adminToken, 201, nil, fmt.Sprintf("schedule for room %s", roomID)) {
			fmt.Printf("[WARN] Failed to seed schedule for room %s\n", roomID)
			continue
		}
	}
	saveLines(roomsOut, roomIDs)

	var dates []string
	today := time.Now()
	for i := 0; i < datesCount; i++ {
		dt := today.AddDate(0, 0, i).Format("2006-01-02")
		dates = append(dates, dt)
	}
	saveLines(datesOut, dates)
	fmt.Printf("Saved %d dates to %s\n", len(dates), datesOut)

	var users []string
	for i := 0; i < userCount; i++ {
		email := uniqEmail("seed_user_")
		reg := map[string]any{
			"email":    email,
			"password": userPass,
			"role":     "user",
		}
		if !post(baseURL+"/register", reg, "", 201, nil, fmt.Sprintf("register user %s", email)) {
			continue
		}
		users = append(users, email)
	}
	saveLines(usersOut, users)
	fmt.Printf("Saved %d user emails to %s\n", len(users), usersOut)

	for i, email := range users {
		var userLogin struct{ Token string }
		if !post(baseURL+"/login", map[string]any{
			"email":    email,
			"password": userPass,
		}, "", 200, &userLogin, fmt.Sprintf("login user %s", email)) {
			continue
		}
		userToken := userLogin.Token

		roomID := roomIDs[rng.Intn(len(roomIDs))]
		date := dates[rng.Intn(len(dates))]

		url := fmt.Sprintf("%s/rooms/%s/slots/list?date=%s", baseURL, roomID, date)
		var slotsList struct {
			Slots []struct {
				ID     string `json:"id"`
				RoomID string `json:"roomId"`
			} `json:"slots"`
		}
		if !get(url, userToken, 200, &slotsList, fmt.Sprintf("get slots for user %s", email)) {
			continue
		}
		if len(slotsList.Slots) == 0 {
			fmt.Printf("[WARN] User[%d] %s: No slots for room %s at %s\n", i, email, roomID, date)
			continue
		}
		slot := slotsList.Slots[rng.Intn(len(slotsList.Slots))]

		bookingReq := map[string]any{
			"slotId":               slot.ID,
			"createConferenceLink": false,
		}
		var bookingResp struct {
			Booking struct {
				ID     string `json:"id"`
				UserID string `json:"userId"`
				SlotID string `json:"slotId"`
				Status string `json:"status"`
			} `json:"booking"`
		}
		if !post(baseURL+"/bookings/create", bookingReq, userToken, 201, &bookingResp, fmt.Sprintf("booking for user %s", email)) {
			continue
		}
		fmt.Printf("User[%d] %s: booked slot %s (bookingId %s)\n", i, email, slot.ID, bookingResp.Booking.ID)
	}
}
