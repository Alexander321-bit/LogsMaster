package application

import (
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/infrastructure"
)

func ProcessActions(args []string) (err error) {
	var argsInfo *infrastructure.ArgsData
	argsInfo, err = infrastructure.ParseArgs(args)
	if err != nil {
		return err
	}
	logs := make([]infrastructure.Log, 0)
	for _, file := range argsInfo.Input {
		var newLogs []infrastructure.Log
		if infrastructure.IsURL(file) {
			newLogs, err = infrastructure.ReadHTTP(file, argsInfo.From, argsInfo.To)
			if err != nil {
				return err
			}
			logs = append(logs, newLogs...)
		} else {
			newLogs, err = infrastructure.ReadFile(file, argsInfo.From, argsInfo.To)
			if err != nil {
				return err
			}
			logs = append(logs, newLogs...)
		}
	}
	var stats domain.Statistics
	stats, err = domain.CollectStatistics(logs)
	if err != nil {
		return err
	}
	stats.Files = argsInfo.Input
	if argsInfo.Format == "json" {
		err = domain.WriteJson(argsInfo.Output, stats)
		if err != nil {
			return err
		}
	} else if argsInfo.Format == "markdown" {
		err = domain.WriteMarkdown(argsInfo.Output, stats)
		if err != nil {
			return err
		}
	} else {
		err = domain.WriteAdoc(argsInfo.Output, stats)
		if err != nil {
			return err
		}
	}
	return nil
}
