# Currency Converter CLI

A simple command-line application written in Go for converting currencies using real-time exchange rates from [Open Exchange Rates](https://openexchangerates.org/).

## Features

- Interactive CLI form for currency conversion
- Fetches live exchange rates from Open Exchange Rates API
- Supports multiple currencies
- Easy to use and extend

## Prerequisites

- Go 1.20 or newer
- An Open Exchange Rates API key

## Installation

1. Clone the repository:
   ```
   git clone https://github.com/yourusername/currency-converter.git
   cd currency-converter
   ```

2. Install dependencies:
   ```
   go mod tidy
   ```

## Usage

1. Create a `.env` file in the project root and add your API key:
   ```
   OPEN_EXCHANGE_RATES_API_KEY=your_api_key_here
   ```

2. Run the application:
   ```
   go run main.go
   ```

3. Follow the interactive prompts to convert currencies.

