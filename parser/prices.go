package parser

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type SteamPriceResponse struct {
	Success     bool   `json:"success"`
	LowestPrice string `json:"lowest_price"`
}

type pricePoint struct {
	price float64
	date  time.Time
}

var (
	history = make(map[string][]pricePoint)
	histMu  sync.Mutex
)

func GetPrice(itemName string) (*SteamPriceResponse, error) {
	itName2 := strings.ReplaceAll(itemName, " ", "%20")
	encodedName := strings.ReplaceAll(itName2, "|", "%7C")
	url := fmt.Sprintf("https://steamcommunity.com/market/priceoverview/?appid=730&currency=1&market_hash_name=%s", encodedName)

	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 429 {
		return nil, fmt.Errorf("429 Too frequent requests to Steam")
	}

	var result SteamPriceResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

func parseSteamPrice(priceStr string) (float64, error) {
	s := strings.ReplaceAll(priceStr, ",", ".")
	s = strings.Map(func(r rune) rune {
		if (r >= '0' && r <= '9') || r == '.' {
			return r
		}
		return -1
	}, s)
	return strconv.ParseFloat(s, 64)
}

func CheckPriceJump(itemName string) (string, float64, bool) {
	resp, err := GetPrice(itemName)
	if err != nil || !resp.Success {
		return "", 0, false
	}

	currentPrice, err := parseSteamPrice(resp.LowestPrice)
	if err != nil {
		return "", 0, false
	}

	histMu.Lock()
	log.Printf("[ANALYZER] Item: %s | Price: %.2f | Run: %d",
		itemName, currentPrice, len(history[itemName])+1)
	histMu.Unlock()

	now := time.Now()

	histMu.Lock()
	defer histMu.Unlock()

	history[itemName] = append(history[itemName], pricePoint{price: currentPrice, date: now})

	var validHistory []pricePoint
	var oldPrice float64

	for _, p := range history[itemName] {
		if now.Sub(p.date) <= 12*time.Hour {
			validHistory = append(validHistory, p)
		}
	}
	history[itemName] = validHistory

	if len(validHistory) > 1 {
		oldPrice = validHistory[0].price

		if oldPrice > 0 {
			change := ((currentPrice - oldPrice) / oldPrice) * 100

			if change >= 15.0 {
				return fmt.Sprintf("%.2f%%", change), currentPrice, true
			}
		}
	}

	return "", 0, false
}
