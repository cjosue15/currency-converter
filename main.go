package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/spf13/viper"
)

type Currency struct {
	Code   string `json:"code"`
	Symbol string `json:"symbol"`
	Label  string `json:"label"`
}

var currencies = map[string]Currency{
	"USD": {"USD", "$", "US Dollar"},
	"GBP": {"GBP", "£", "British Pound"},
	"PEN": {"PEN", "S/", "Peruvian Sol"},
	"EUR": {"EUR", "€", "Euro"},
}

func main() {
	var amount string
	var fromCode string
	var toCode string

	viper.SetConfigFile(".env")
	errEnv := viper.ReadInConfig()

	if errEnv != nil {
		log.Fatalf("Error while reading config file %s", errEnv)
		return
	}

	opts := []huh.Option[string]{}

	for _, currency := range currencies {
		opts = append(opts, huh.NewOption(currency.Symbol+" "+currency.Label, currency.Code))
	}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("What is your base currency?").
				Options(
					opts...,
				).
				Value(&fromCode),

			huh.NewSelect[string]().
				Title("What do you want to convert into?").
				Options(
					opts...,
				).Validate(
				func(input string) error {
					if input == fromCode {
						return errors.New("please select a different currency than the base currency")
					}

					return nil
				},
			).Value(&toCode),

			huh.NewInput().
				Title("How much to convert?").Validate(
				func(input string) error {
					if _, err := strconv.ParseFloat(input, 64); err != nil {
						return errors.New("please enter a valid number")
					}
					return nil
				},
			).
				Value(&amount),
		),
	)

	err := form.Run()
	if errors.Is(err, huh.ErrUserAborted) {
		fmt.Fprintln(os.Stderr, "User exited the form")
		os.Exit(1)
	}

	appId, exists := viper.Get("API_TOKEN").(string)

	if !exists {
		fmt.Fprintln(os.Stderr, "API_TOKEN environment variable not set")
		return
	}

	url := "https://openexchangerates.org/api/latest.json"
	req, err := http.NewRequest("GET", url, nil)

	if err != nil {
		log.Fatal("Failed to create the request", err)
		return
	}

	var symbols []string

	for code := range currencies {
		symbols = append(symbols, code)
	}

	query := req.URL.Query()
	query.Add("app_id", appId)
	query.Add("symbols", strings.Join(symbols, ","))
	req.URL.RawQuery = query.Encode()

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal("Failed to send the request", err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal("Failed to read the response body", err)
		return
	}

	var result struct {
		Rates map[string]float64 `json:"rates"`
		Base  string             `json:"base"`
	}

	err = json.Unmarshal(body, &result)

	if err != nil {
		log.Fatal("Failed to parse the response body", err)
		return
	}

	fromCurrency, _ := currencies[fromCode]
	toCurrency, _ := currencies[toCode]

	amountFloat, err := strconv.ParseFloat(amount, 64)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Invalid amount:", err)
		return
	}

	rateFrom := result.Rates[fromCurrency.Code]
	rateTo := result.Rates[toCurrency.Code]

	converted := amountFloat * (rateTo / rateFrom)

	fmt.Printf("%s%s %s converts to %s%s %s", fromCurrency.Symbol, amount, fromCurrency.Code, toCurrency.Symbol, fmt.Sprintf("%.2f", converted), toCurrency.Code)
}
