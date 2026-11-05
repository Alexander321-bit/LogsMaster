package infrastructure

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type ArgsData struct {
	Input  []string
	Output string
	Format string
	From   time.Time
	To     time.Time
}

func IsURL(s string) bool {
	_, err := url.ParseRequestURI(s)
	if err != nil {
		return false
	}
	if strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") {
		return true
	}
	return false
}

func parseTime(date string, flag bool) (dateTime time.Time, err error) {
	dateTime, err = time.Parse("2006-01-02", date)
	if err == nil {
		if flag {
			dateTime = dateTime.AddDate(0, 0, 1)
			dateTime = dateTime.Add(-1 * time.Microsecond)
		}
		return dateTime, nil
	}
	dateTime, err = time.Parse("2006-01-02T15:04:05", date)
	if err == nil {
		if flag {
			dateTime = dateTime.Add(time.Second)
			dateTime = dateTime.Add(-1 * time.Microsecond)
		}
		return dateTime, nil
	}
	dateTime, err = time.Parse(time.RFC3339, date)
	if err == nil {
		return dateTime, nil
	}
	return time.Time{}, &UsageError{
		Err: err,
	}
}

func ParseArgs(data []string) (args *ArgsData, err error) {
	args = &ArgsData{}
	i := 0
	if len(data) <= 1 || (data[0] != "-p" && data[0] != "--path") {
		return &ArgsData{}, &UsageError{
			Err: fmt.Errorf("invalid args format"),
		}
	}
	i = 1
	for ; i < len(data) && !strings.HasPrefix(data[i], "-"); i++ {
		if IsURL(data[i]) {
			args.Input = append(args.Input, data[i])
		} else {
			var matches []string
			matches, err = filepath.Glob(data[i])
			if err != nil {
				return &ArgsData{}, &UsageError{
					Err: err,
				}
			}
			flag := false
			for _, chr := range data[i] {
				if chr == '*' || chr == '?' || chr == '[' || chr == ']' {
					flag = true
				}
			}
			if !flag && len(matches) == 0 {
				return &ArgsData{}, &UsageError{
					Err: fmt.Errorf("incorrect file path"),
				}
			}
			for _, match := range matches {
				if strings.HasSuffix(match, ".txt") || strings.HasSuffix(match, ".log") {
					args.Input = append(args.Input, match)
				} else {
					return &ArgsData{}, &UsageError{
						Err: fmt.Errorf("incorrect input file format"),
					}
				}
			}
		}
	}
	if i+1 >= len(data) {
		return &ArgsData{}, &UsageError{
			Err: fmt.Errorf("invalid args format"),
		}
	}
	if data[i] == "-f" || data[i] == "--format" {
		args.Format = data[i+1]
		if args.Format != "json" && args.Format != "markdown" && args.Format != "adoc" {
			return &ArgsData{}, &UsageError{
				Err: fmt.Errorf("invalid output format"),
			}
		}
		i += 2
	}
	if i+1 >= len(data) || (data[i] != "-o" && data[i] != "--output") {
		return &ArgsData{}, &UsageError{
			Err: fmt.Errorf("invalid args format"),
		}
	}
	args.Output = data[i+1]
	if args.Format == "json" {
		if !strings.HasSuffix(args.Output, ".json") {
			return &ArgsData{}, &UsageError{
				Err: fmt.Errorf("invalid output format"),
			}
		}
	} else if args.Format == "markdown" {
		if !strings.HasSuffix(args.Output, ".md") {
			return &ArgsData{}, &UsageError{
				Err: fmt.Errorf("invalid output format"),
			}
		}
	} else if args.Format == "adoc" {
		if !strings.HasSuffix(args.Output, ".ad") {
			return &ArgsData{}, &UsageError{
				Err: fmt.Errorf("invalid output format"),
			}
		}
	} else {
		if strings.HasSuffix(args.Output, ".ad") {
			args.Format = "adoc"
		} else if strings.HasSuffix(args.Output, ".md") {
			args.Format = "markdown"
		} else if strings.HasSuffix(args.Output, ".json") {
			args.Format = "json"
		} else {
			return &ArgsData{}, &UsageError{
				Err: fmt.Errorf("invalid output format"),
			}
		}
	}
	if _, err = os.Stat(args.Output); err == nil {
		return &ArgsData{}, &UsageError{
			Err: fmt.Errorf("output file already exists"),
		}
	}
	i += 2
	if i+1 < len(data) && data[i] == "--from" {
		args.From, err = parseTime(data[i+1], false)
		if err != nil {
			return &ArgsData{}, err
		}
		i += 2
	}
	hasTo := false
	if i+1 < len(data) && data[i] == "--to" {
		args.To, err = parseTime(data[i+1], false)
		if err != nil {
			return &ArgsData{}, err
		}
		i += 2
		hasTo = true
	} else {
		args.To, err = time.Parse("2006-01-02", "2099-12-31")
		if err != nil {
			return &ArgsData{}, err
		}
	}
	if args.From.After(args.To) || args.From.Equal(args.To) {
		return &ArgsData{}, &UsageError{
			Err: fmt.Errorf("from is more than to"),
		}
	}
	if hasTo {
		args.To, err = parseTime(data[i-1], true)
		if err != nil {
			return &ArgsData{}, err
		}
	}
	if i != len(data) {
		return &ArgsData{}, &UsageError{
			Err: fmt.Errorf("invalid args format"),
		}
	}
	return args, nil
}
