package infrastructure

import (
	"fmt"
	"net"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type UsageError struct {
	Err error
}

func (e *UsageError) Error() string {
	return e.Err.Error()
}
func (e *UsageError) Unwrap() error {
	return e.Err
}

type HTTPRequest struct {
	URL             *url.URL
	ProtocolVersion string
}

func parseHTTP(data string) (request HTTPRequest, err error) {
	var matched bool
	matched, err = regexp.MatchString("^[A-Z]* [^ ]+ (HTTP/[01239.]*|grpc)$", data)
	if err != nil {
		return HTTPRequest{}, err
	}
	if !matched {
		return HTTPRequest{}, fmt.Errorf("invalid http request format")
	}
	i := 0
	for ; i < len(data); i++ {
		if data[i] == ' ' {
			break
		}
	}
	method := data[:i]
	methods := map[string]struct{}{
		"GET":     struct{}{},
		"HEAD":    struct{}{},
		"POST":    struct{}{},
		"PUT":     struct{}{},
		"DELETE":  struct{}{},
		"CONNECT": struct{}{},
		"OPTIONS": struct{}{},
		"TRACE":   struct{}{},
		"PATCH":   struct{}{},
	}
	_, exists := methods[method]
	if !exists {
		return HTTPRequest{}, fmt.Errorf("invalid http request method")
	}
	i++
	st := i
	for ; i < len(data); i++ {
		if data[i] == ' ' {
			break
		}
	}
	if i >= len(data) {
		return HTTPRequest{}, fmt.Errorf("invalid http request format")
	}
	request.URL, err = url.Parse(data[st:i])
	if err != nil {
		return HTTPRequest{}, err
	}
	request.ProtocolVersion = data[i+1:]
	if request.ProtocolVersion == "grpc" {
		return request, nil
	}
	if len(request.ProtocolVersion) < 5 {
		return HTTPRequest{}, fmt.Errorf("invalid http request protocol version")
	}
	return request, nil
}

type Log struct {
	TimeLocal     time.Time
	Request       HTTPRequest
	Status        int
	BodyBytesSent int64
}

func ParseLog(data string) (log Log, err error) {
	i := 0
	pos := strings.IndexByte(data, ' ')
	if pos == -1 {
		return Log{}, fmt.Errorf("invalid log format")
	}
	i = pos
	remoteAddr := net.ParseIP(data[:pos])
	if remoteAddr == nil {
		return Log{}, fmt.Errorf("invalid remote address")
	}
	i++
	if i+2 >= len(data) || data[i] != '-' {
		return Log{}, fmt.Errorf("invalid log format")
	}
	i += 2
	pos = strings.IndexByte(data[i:], ' ')
	if pos == -1 {
		return Log{}, fmt.Errorf("invalid log format")
	}
	pos += i
	i = pos + 1
	if i >= len(data) || data[i] != '[' {
		return Log{}, fmt.Errorf("invalid log format")
	}
	pos = strings.IndexByte(data[i:], ']')
	if pos == -1 {
		return Log{}, fmt.Errorf("invalid log format")
	}
	pos += i
	dataStr := data[i+1 : pos]
	if len(dataStr) >= 2 && dataStr[1] == '/' {
		dataStr = "0" + dataStr
	}
	log.TimeLocal, err = time.Parse("02/Jan/2006:15:04:05 -0700", dataStr)
	if err != nil {
		return Log{}, err
	}
	i = pos + 1
	if i >= len(data) || data[i] != ' ' {
		return Log{}, fmt.Errorf("invalid log format")
	}
	i++
	if i >= len(data) || data[i] != '"' {
		return Log{}, fmt.Errorf("invalid log format")
	}
	pos = strings.IndexByte(data[i+1:], '"')
	if pos == -1 {
		return Log{}, fmt.Errorf("invalid log format")
	}
	pos += i + 1
	log.Request, err = parseHTTP(data[i+1 : pos])
	if err != nil {
		return Log{}, err
	}
	i = pos + 1
	if i+1 >= len(data) || data[i] != ' ' {
		return Log{}, fmt.Errorf("invalid log format")
	}
	i++
	pos = strings.IndexByte(data[i:], ' ')
	if pos == -1 {
		return Log{}, fmt.Errorf("invalid log format")
	}
	pos += i
	log.Status, err = strconv.Atoi(data[i:pos])
	if !(log.Status >= 100 && log.Status <= 599) {
		return Log{}, fmt.Errorf("invalid log status")
	}
	i = pos + 1
	if i >= len(data) {
		return Log{}, fmt.Errorf("invalid log format")
	}
	pos = strings.IndexByte(data[i:], ' ')
	if pos == -1 {
		return Log{}, fmt.Errorf("invalid log format")
	}
	pos += i
	log.BodyBytesSent, err = strconv.ParseInt(data[i:pos], 10, 64)
	if err != nil {
		return Log{}, err
	}
	if log.BodyBytesSent < 0 {
		return Log{}, fmt.Errorf("BodyBytesSent can't be negative")
	}
	i = pos + 1
	if i+1 >= len(data) || data[i] != '"' {
		return Log{}, fmt.Errorf("invalid log format")
	}
	pos = strings.IndexByte(data[i+1:], '"')
	if pos == -1 {
		return Log{}, fmt.Errorf("invalid log format")
	}
	pos += i + 1
	refererData := data[i+1 : pos]
	if refererData != "-" {
		_, err = url.Parse(refererData)
		if err != nil {
			return Log{}, err
		}
	}
	i = pos + 1
	if i+2 >= len(data) || data[i] != ' ' || data[i+1] != '"' {
		return Log{}, fmt.Errorf("invalid log format")
	}
	i++
	pos = strings.IndexByte(data[i+1:], '"')
	if pos == -1 {
		return Log{}, fmt.Errorf("invalid log format")
	}
	pos += i + 1
	if pos+1 < len(data) {
		return Log{}, fmt.Errorf("invalid log format")
	}
	return log, nil
}
