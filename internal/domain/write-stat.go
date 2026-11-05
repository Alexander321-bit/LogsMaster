package domain

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"strings"
	"unicode/utf8"
)

func formatInteger(num int64) string {
	res := ""
	for num > 0 {
		if num < 1000 {
			if res != "" {
				res = "_" + res
			}
			res = fmt.Sprintf("%d", num) + res
			break
		}
		if len(res) > 0 {
			res = "_" + res
		}
		rem := fmt.Sprintf("%d", num%1000)
		if len(rem) == 2 {
			rem = "0" + rem
		} else if len(rem) == 1 {
			rem = "00" + rem
		}
		res = fmt.Sprintf("%s", rem) + res
		num /= 1000
	}
	if len(res) == 0 {
		res = "0"
	}
	return res
}

func formatFloat(num float64) string {
	rounded := int64(math.Round(num * 100))
	intPart := rounded / 100
	fracPart := rounded % 100
	res := formatInteger(intPart)
	if fracPart >= 10 {
		res += fmt.Sprintf(".%d", fracPart)
	} else {
		res += fmt.Sprintf(".0%d", fracPart)
	}
	return res
}

func toCenter(data string, size int) string {
	remains := size - utf8.RuneCountInString(data)
	left := (remains + 1) / 2
	right := remains / 2
	return strings.Repeat(" ", left) + data + strings.Repeat(" ", right)
}

func WriteJson(path string, stats Statistics) (err error) {
	data := map[string]any{
		"files":              stats.Files,
		"totalRequestsCount": stats.totalRequestsCount,
		"responseSizeInBytes": map[string]any{
			"average": math.Round(stats.average*100) / 100,
			"max":     stats.max,
			"p95":     math.Round(stats.p95*100) / 100,
		},
		"uniqueProtocols": stats.uniqueProtocols,
	}
	resources := make([]map[string]any, 0, len(stats.Resources))
	for _, resource := range stats.Resources {
		resources = append(resources, map[string]any{
			"resource":           resource.ResourceName,
			"totalRequestsCount": resource.ResourceCount,
		})
	}
	data["resources"] = resources
	responseCodes := make([]map[string]any, 0, len(stats.ResponseCodes))
	for code, cnt := range stats.ResponseCodes {
		responseCodes = append(responseCodes, map[string]any{
			"code":                code,
			"totalResponsesCount": cnt,
		})
	}
	data["responseCodes"] = responseCodes
	requestsPerDate := make([]map[string]any, 0, len(stats.RequestsPerDate))
	for _, data := range stats.RequestsPerDate {
		requestsPerDate = append(requestsPerDate, map[string]any{
			"date":                    data.Date,
			"weekday":                 data.Weekday,
			"totalRequestsCount":      data.TotalRequestsCount,
			"totalRequestsPercentage": math.Round(data.TotalRequestsPercentage*100.0) / 100,
		})
	}
	data["requestsPerDate"] = requestsPerDate
	var result []byte
	result, err = json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	err = os.WriteFile(path, result, 0600)
	if err != nil {
		return err
	}
	return nil
}

func WriteMarkdown(path string, stats Statistics) (err error) {
	var data string
	data = "#### Общая информация\n\n"
	data += "|        Метрика             |"
	maxLength := 8
	for _, file := range stats.Files {
		maxLength = max(maxLength, utf8.RuneCountInString(file))
	}
	maxLength = max(maxLength, utf8.RuneCountInString(formatInteger(int64(stats.totalRequestsCount))))
	maxLength = max(maxLength, utf8.RuneCountInString(formatInteger(stats.max))+1)
	maxLength = max(maxLength, utf8.RuneCountInString(formatFloat(stats.p95))+1)
	maxLength = max(maxLength, utf8.RuneCountInString(formatFloat(stats.average))+1)
	data += toCenter("Значение", maxLength) + "|\n"
	data += "|:--------------------------:|" + strings.Repeat("-", maxLength-1) + ":|\n"
	data += "|" + toCenter("Файл(ы)", 28) + "|"
	if len(stats.Files) == 0 {
		data += strings.Repeat(" ", maxLength) + "|\n"
	} else {
		for i, file := range stats.Files {
			data += toCenter(file, maxLength) + "|\n"
			if i+1 < len(stats.Files) {
				data += "|" + strings.Repeat(" ", 28) + "|"
			}
		}
	}
	data += "|" + toCenter("Количество запросов", 28) + "|"
	data += toCenter(formatInteger(int64(stats.totalRequestsCount)), maxLength) + "|\n"
	data += "|" + toCenter("Максимальный размер ответа", 28) + "|"
	data += toCenter(formatInteger(stats.max)+"b", maxLength) + "|\n"
	data += "|" + toCenter("Средний размер ответа", 28) + "|"
	data += toCenter(formatFloat(stats.average)+"b", maxLength) + "|\n"
	data += "|" + toCenter("95p размера ответа", 28) + "|"
	data += toCenter(formatFloat(stats.p95)+"b", maxLength) + "|\n"
	data += "\n#### Запрашиваемые ресурсы\n\n"
	maxLength = 6
	maxLength1 := 10
	for _, resourceData := range stats.Resources {
		maxLength = max(maxLength, utf8.RuneCountInString(resourceData.ResourceName)+2)
		maxLength1 = max(maxLength1, utf8.RuneCountInString(formatInteger(int64(resourceData.ResourceCount))))
	}
	data += "|" + toCenter("Ресурс", maxLength) + "|" + toCenter("Количество", maxLength1) + "|\n"
	data += "|:" + strings.Repeat("-", maxLength-2) + ":|" + strings.Repeat("-", maxLength1-1) + ":|\n"
	for _, resourceData := range stats.Resources {
		data += "|" + toCenter("`"+resourceData.ResourceName+"`", maxLength) + "|"
		data += toCenter(formatInteger(int64(resourceData.ResourceCount)), maxLength1) + "|\n"
	}
	data += "\n#### Коды ответа\n\n"
	maxLength = 3
	maxLength1 = 10
	for code, cnt := range stats.ResponseCodes {
		maxLength = max(maxLength, utf8.RuneCountInString(http.StatusText(code)))
		maxLength1 = max(maxLength1, utf8.RuneCountInString(formatInteger(cnt)))
	}
	data += "| Код |" + toCenter("Имя", maxLength) + "|" + toCenter("Количество", maxLength1) + "|\n"
	data += "|:---:|:" + strings.Repeat("-", maxLength-2) + ":|" + strings.Repeat("-", maxLength1-1) + ":|\n"
	for code, cnt := range stats.ResponseCodes {
		data += "|" + toCenter(formatInteger(int64(code)), 5) + "|"
		data += toCenter(http.StatusText(code), maxLength) + "|"
		data += toCenter(formatInteger(cnt), maxLength1) + "|\n"
	}
	data += "\n#### Статистика по датам\n\n"
	maxLength = 10
	maxLength1 = 7
	for _, date := range stats.RequestsPerDate {
		maxLength = max(maxLength, utf8.RuneCountInString(formatInteger(int64(date.TotalRequestsCount))))
		maxLength1 = max(maxLength1, utf8.RuneCountInString(formatFloat(date.TotalRequestsPercentage)))
	}
	data += "|" + toCenter("Дата", 10) + "|День недели|" + toCenter("Количество", maxLength) + "|"
	data += toCenter("Процент", maxLength1) + "|\n"
	data += "|:" + strings.Repeat("-", 8) + ":|:" + strings.Repeat("-", 9) + ":|:" +
		strings.Repeat("-", maxLength-2) + ":|" + strings.Repeat("-", maxLength1-1) + ":|\n"
	for _, date := range stats.RequestsPerDate {
		data += "|" + toCenter(date.Date, 10) + "|" + toCenter(date.Weekday, 11) + "|" +
			toCenter(formatInteger(int64(date.TotalRequestsCount)), maxLength) + "|" +
			toCenter(formatFloat(date.TotalRequestsPercentage), maxLength1) + "|\n"
	}
	err = os.WriteFile(path, []byte(data), 0600)
	if err != nil {
		return err
	}
	return nil
}

func WriteAdoc(path string, stats Statistics) (err error) {
	var data string
	data = "== Общая информация\n\n"
	data += "[width=\"100%\",cols=\"^22%,>78%\",options=\"header\",]\n"
	data += "|===\n"
	data += "|Метрика |Значение\n"
	data += "|Файлы |"
	if len(stats.Files) == 0 {
		data += " \n"
	} else {
		for i, file := range stats.Files {
			data += file + "\n"
			if i < len(stats.Files)-1 {
				data += "| |"
			}
		}
	}
	data += "|Количество запросов |"
	data += formatInteger(int64(stats.totalRequestsCount)) + "\n"
	data += "|Максимальный размер ответа |"
	data += formatInteger(stats.max) + "b\n"
	data += "|Средний размер ответа |"
	data += formatFloat(stats.average) + "b\n"
	data += "|95p размера ответа |"
	data += formatFloat(stats.p95) + "b\n"
	data += "|===\n\n"
	data += "== Запрашиваемые ресурсы\n\n"
	data += "[cols=\"^,>\",options=\"header\",]\n"
	data += "|===\n"
	data += "|Ресурс |Количество\n"
	for _, resourceData := range stats.Resources {
		data += "|`" + resourceData.ResourceName + "` |"
		data += formatInteger(int64(resourceData.ResourceCount)) + "\n"
	}
	data += "|===\n\n"
	data += "== Коды ответа\n\n"
	data += "[cols=\"^,^,>\",options=\"header\",]\n"
	data += "|===\n"
	data += "|Код |Имя |Количество\n"
	for code, cnt := range stats.ResponseCodes {
		data += "|" + formatInteger(int64(code)) + " |"
		data += http.StatusText(code) + " |"
		data += formatInteger(cnt) + "\n"
	}
	data += "|===\n\n"
	data += "== Статистика по датам\n\n"
	data += "[cols=\"^,^,^,>\",options=\"header\",]\n"
	data += "|===\n"
	data += "|Дата |День недели |Количество |Процент\n"
	for _, date := range stats.RequestsPerDate {
		data += "|" + date.Date + " |" + date.Weekday + " |" + formatInteger(int64(date.TotalRequestsCount)) + " |" +
			formatFloat(date.TotalRequestsPercentage) + "\n"
	}
	data += "|===\n"
	err = os.WriteFile(path, []byte(data), 0600)
	if err != nil {
		return err
	}
	return nil
}
