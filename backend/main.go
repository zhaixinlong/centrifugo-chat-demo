package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var hmacSecret = []byte("super-secret") // 与 config.yml client.token.hmac_secret_key 一致
var apiKey = "api-key-secret"           // 与 config.yml http.api_key 一致

// --- CORS 中间件 ---
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 允许所有域访问，可以根据需要改成指定域
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// 预检请求 (OPTIONS) 直接返回 200
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// --- 用户鉴权接口 ---
func tokenHandler(w http.ResponseWriter, r *http.Request) {
	user := r.URL.Query().Get("user")
	if user == "" {
		http.Error(w, "missing user", http.StatusBadRequest)
		return
	}

	claims := jwt.MapClaims{
		"sub": user,
		"exp": time.Now().Add(time.Hour).Unix(),
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token, _ := t.SignedString(hmacSecret)

	fmt.Printf("user: %s, token: %s\n", user, token)

	resp := map[string]string{"token": token}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// --- 消息发送接口 ---
func sendMessageHandler(w http.ResponseWriter, r *http.Request) {
	type Req struct {
		Channel string `json:"channel"`
		Message string `json:"message"`
	}
	var req Req
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	fmt.Printf("channel: %s, message: %s\n", req.Channel, req.Message)

	payload := map[string]interface{}{
		"method": "publish",
		"params": map[string]interface{}{
			"channel": req.Channel,
			"data": map[string]string{
				"text": req.Message,
			},
		},
	}
	b, _ := json.Marshal(payload)
	fmt.Printf("payload: %s\n", string(b))

	// reqApi, _ := http.NewRequest("POST", "http://centrifugo:8000/api", bytes.NewBuffer(b))
	reqApi, _ := http.NewRequest("POST", "http://192.168.0.100:8000/api", bytes.NewBuffer(b))
	reqApi.Header.Set("Content-Type", "application/json")
	reqApi.Header.Set("Authorization", "apikey "+apiKey)

	client := &http.Client{}
	resp, err := client.Do(reqApi)
	if err != nil {
		fmt.Printf("err: %v\n", err)
		http.Error(w, err.Error(), 500)
		return
	}
	fmt.Printf("resp: %v\n", resp)

	defer resp.Body.Close()

	w.WriteHeader(http.StatusOK)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/token", tokenHandler)
	mux.HandleFunc("/send", sendMessageHandler)

	log.Println("Backend running at :8080")
	log.Fatal(http.ListenAndServe(":8080", withCORS(mux)))
}
