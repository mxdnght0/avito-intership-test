package e2e

import (
	"bytes"
	"encoding/json"
	"math/rand"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const baseURL = "http://localhost:8080"

func mustPost(t *testing.T, url string, body any, token string, wantStatus int) *http.Response {
	data, _ := json.Marshal(body)
	req, err := http.NewRequest("POST", url, bytes.NewReader(data))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, wantStatus, resp.StatusCode, "URL: %s", url)
	return resp
}

func mustGet(t *testing.T, url, token string, wantStatus int) *http.Response {
	req, err := http.NewRequest("GET", url, nil)
	require.NoError(t, err)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, wantStatus, resp.StatusCode, "URL: %s", url)
	return resp
}

type scenarioData struct {
	UserToken  string
	AdminToken string
	RoomID     string
	SlotID     string
}

func uniqEmail(prefix string) string {
	return prefix + strconv.FormatInt(time.Now().UnixNano(), 36) + strconv.Itoa(rand.Intn(10000)) + "@test.com"
}

func prepareBookingScenario(t *testing.T) scenarioData {
	var out scenarioData

	userEmail := uniqEmail("user_e2e_")
	adminEmail := uniqEmail("admin_e2e_")

	reg := map[string]any{"email": userEmail, "password": "12345", "role": "user"}
	resp := mustPost(t, baseURL+"/register", reg, "", 201)
	_ = resp.Body.Close()

	loginReq := map[string]any{"email": userEmail, "password": "12345"}
	resp = mustPost(t, baseURL+"/login", loginReq, "", 200)
	var loginResp struct{ Token string }
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&loginResp))
	_ = resp.Body.Close()
	out.UserToken = loginResp.Token

	regAdmin := map[string]any{"email": adminEmail, "password": "1admin1", "role": "admin"}
	resp = mustPost(t, baseURL+"/register", regAdmin, "", 201)
	_ = resp.Body.Close()

	loginReqAdmin := map[string]any{"email": adminEmail, "password": "1admin1"}
	resp = mustPost(t, baseURL+"/login", loginReqAdmin, "", 200)
	var loginRespAdmin struct{ Token string }
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&loginRespAdmin))
	_ = resp.Body.Close()
	out.AdminToken = loginRespAdmin.Token

	createRoom := map[string]any{
		"name":        "E2E Test Room",
		"description": "desc",
		"capacity":    3,
	}
	resp = mustPost(t, baseURL+"/rooms/create", createRoom, out.AdminToken, 201)
	var roomResp struct {
		Room struct {
			ID string
		}
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&roomResp))
	_ = resp.Body.Close()
	out.RoomID = roomResp.Room.ID

	start := "10:00"
	end := "12:00"
	tomorrow := time.Now().AddDate(0, 0, 1)
	weekday := int(tomorrow.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	createSched := map[string]any{
		"roomId":     out.RoomID,
		"daysOfWeek": []int{weekday},
		"startTime":  start,
		"endTime":    end,
	}
	resp = mustPost(t, baseURL+"/rooms/"+out.RoomID+"/schedule/create", createSched, out.AdminToken, 201)
	_ = resp.Body.Close()

	slotsURL := baseURL + "/rooms/" + out.RoomID + "/slots/list?date=" + tomorrow.Format("2006-01-02")
	resp = mustGet(t, slotsURL, out.UserToken, 200)
	var slotsList struct {
		Slots []struct {
			ID     string `json:"id"`
			RoomID string `json:"roomId"`
		} `json:"slots"`
	}

	require.NoError(t, json.NewDecoder(resp.Body).Decode(&slotsList))
	_ = resp.Body.Close()
	require.NotEmpty(t, slotsList.Slots)
	out.SlotID = slotsList.Slots[0].ID

	return out
}

func createBooking(t *testing.T, userToken, slotID string) string {
	body := map[string]any{
		"slotId":               slotID,
		"createConferenceLink": false,
	}
	resp := mustPost(t, baseURL+"/bookings/create", body, userToken, 201)
	var bookingResp struct {
		Booking struct {
			ID     string `json:"id"`
			UserID string `json:"userId"`
			SlotID string `json:"slotId"`
			Status string `json:"status"`
		} `json:"booking"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&bookingResp))
	_ = resp.Body.Close()
	require.NotEmpty(t, bookingResp.Booking.ID)
	require.Equal(t, slotID, bookingResp.Booking.SlotID)

	return bookingResp.Booking.ID
}

func TestE2E_Booking_Creation(t *testing.T) {
	data := prepareBookingScenario(t)
	bookingID := createBooking(t, data.UserToken, data.SlotID)
	require.NotEmpty(t, bookingID)
}

func TestE2E_Booking_Cancel(t *testing.T) {
	data := prepareBookingScenario(t)
	bookingID := createBooking(t, data.UserToken, data.SlotID)

	cancelReq := map[string]any{}

	url := baseURL + "/bookings/" + bookingID + "/cancel/"

	resp := mustPost(t, url, cancelReq, data.UserToken, 200)
	var cancelResp struct {
		Booking struct {
			ID     string `json:"id"`
			UserID string `json:"userId"`
			SlotID string `json:"slotId"`
			Status string `json:"status"`
		} `json:"booking"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&cancelResp))
	_ = resp.Body.Close()
	require.Equal(t, bookingID, cancelResp.Booking.ID)
	require.Equal(t, "canceled", cancelResp.Booking.Status)
}
