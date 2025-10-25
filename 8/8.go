package main

import (
	"fmt"
	"os"
	"time"

	"github.com/beevik/ntp"
)

const (
	ntpServer  = "pool.ntp.org"
	timeFormat = "2006-01-02 15:04:05.000 MST"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	//получаем точное смещение с NTP-сервера
	response, err := ntp.Query(ntpServer)
	if err != nil {
		return fmt.Errorf("не удалось получить время с NTP-сервера %s: %w", ntpServer, err)
	}

	//корректируем локальное время с учетом смещения
	ntpTime := time.Now().Add(response.ClockOffset)
	localTime := time.Now()

	fmt.Printf("Текущее время по NTP: %s\n", ntpTime.Format(timeFormat))
	fmt.Printf("Локальное время:      %s\n", localTime.Format(timeFormat))
	fmt.Printf("Смещение часов:       %v\n", response.ClockOffset.Round(time.Millisecond))
	fmt.Printf("Задержка сети:        %v\n", response.RTT.Round(time.Millisecond))

	return nil
}
