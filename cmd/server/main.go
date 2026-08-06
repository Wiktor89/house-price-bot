package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"house-price-bot/internal/analyze"
	"house-price-bot/internal/house"
)

type chatRequest struct {
	Message string `json:"message"`
	Cookie  string `json:"cookie"`
}

type chatResponse struct {
	Reply string `json:"reply"`
}

func main() {
	house.LoadEnvFile(".env")
	addr := env("HOST", "0.0.0.0") + ":" + env("PORT", "8000")

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir("web")))
	mux.HandleFunc("/api/chat", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req chatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, chatResponse{Reply: "Не понял запрос."})
			return
		}
		client := house.NewClientWithCookie(req.Cookie)
		client.Log.Add("старт запроса")
		if client.CookieLen() > 0 {
			client.Log.Add("cookie: %d символов", client.CookieLen())
			log.Printf("chat cookie len=%d", client.CookieLen())
		} else {
			client.Log.Add("cookie: не передан")
		}
		if p := strings.TrimSpace(os.Getenv("HOUSE_PROXY")); p != "" {
			client.Log.Add("прокси: включён")
		}
		reply := handleMessage(client, req.Message)
		writeJSON(w, http.StatusOK, chatResponse{Reply: reply})
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	log.Printf("house-price-bot on http://%s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func handleMessage(client *house.Client, message string) string {
	msg := strings.TrimSpace(message)
	if msg == "" {
		return "Пришлите ссылку на объявление, например:\n" + house.OfferURL("331438749")
	}
	id, ok := house.ExtractOfferID(msg)
	if !ok {
		if strings.Contains(msg, "_CIAN") || strings.Contains(msg, "cookie") || strings.Count(msg, "=") > 3 {
			return "Похоже, в поле ссылки вставлен **cookie**, а не URL.\n\nСсылку — в верхнее поле.\nCookie — в нижнее." + client.Log.Text()
		}
		return "Нужна ссылка вида `/sale/flat/<id>/`.\nМожно просто вставить URL объявления." + client.Log.Text()
	}

	offer, _, err := client.FetchOffer(id)
	if err != nil {
		return "Ошибка загрузки объявления: " + err.Error() + client.Log.Text()
	}
	comps, err := client.FetchComps(offer)
	if err != nil {
		return "Объявление прочитал, но аналоги не собрались: " + err.Error() + client.Log.Text()
	}
	return analyze.Evaluate(offer, comps, time.Now()).Summary + client.Log.Text()
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
