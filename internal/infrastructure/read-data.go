package infrastructure

import (
	"bufio"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

func ReadFile(path string, from, to time.Time) (logs []Log, err error) {
	var file *os.File
	file, err = os.Open(path)
	if err != nil {
		return nil, &UsageError{
			Err: err,
		}
	}
	defer func() {
		closeErr := file.Close()
		if err == nil {
			err = closeErr
		}
	}()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		var logg Log
		logg, err = ParseLog(line)
		if err != nil {
			log.Println("WARN", err)
			continue
		}
		if logg.TimeLocal.Equal(from) || logg.TimeLocal.Equal(to) ||
			logg.TimeLocal.After(from) && logg.TimeLocal.Before(to) {
			logs = append(logs, logg)
		}
	}
	if err = scanner.Err(); err != nil {
		return nil, err
	}
	return logs, nil
}

func ReadHTTP(url string, from, to time.Time) (logs []Log, err error) {
	var resp *http.Response
	client := http.Client{
		Timeout: 5 * time.Second,
	}
	resp, err = client.Get(url)
	if err != nil {
		return nil, err
	}
	defer func() {
		closeErr := resp.Body.Close()
		if err == nil {
			err = closeErr
		}
	}()
	if resp.StatusCode == 404 {
		return nil, &UsageError{
			Err: fmt.Errorf("http status code 404"),
		}
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("non ok http status code %d", resp.StatusCode)
	}
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()
		var logg Log
		logg, err = ParseLog(line)
		if err != nil {
			log.Println("WARN", err)
			continue
		}
		if logg.TimeLocal.Equal(from) || logg.TimeLocal.Equal(to) ||
			logg.TimeLocal.After(from) && logg.TimeLocal.Before(to) {
			logs = append(logs, logg)
		}
	}
	if err = scanner.Err(); err != nil {
		return nil, err
	}
	return logs, nil
}
