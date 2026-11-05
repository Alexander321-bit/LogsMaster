package domain

import (
	"slices"
	"sort"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/infrastructure"
)

type DateData struct {
	Date                    string
	Weekday                 string
	TotalRequestsCount      int
	TotalRequestsPercentage float64
}

type ResourceData struct {
	ResourceName  string
	ResourceCount int
}
type Statistics struct {
	Files              []string
	totalRequestsCount int
	average            float64
	max                int64
	p95                float64
	Resources          []ResourceData
	ResponseCodes      map[int]int64
	RequestsPerDate    []DateData
	uniqueProtocols    []string
}

func CollectStatistics(logs []infrastructure.Log) (stats Statistics, err error) {
	stats.totalRequestsCount = len(logs)
	stats.max = 0
	tmp := make(map[string]*DateData)
	tmpResources := make(map[string]int)
	protocolsSet := make(map[string]struct{})
	stats.ResponseCodes = make(map[int]int64)
	sizes := make([]int64, 0, len(logs))
	for _, log := range logs {
		stats.average += float64(log.BodyBytesSent)
		stats.max = max(stats.max, log.BodyBytesSent)
		sizes = append(sizes, log.BodyBytesSent)
		tmpResources[log.Request.URL.String()] += 1
		date := log.TimeLocal.Format("2006-01-02")
		weekday := log.TimeLocal.Weekday().String()
		_, exists := tmp[date]
		if !exists {
			tmp[date] = &DateData{
				Date:                    date,
				Weekday:                 weekday,
				TotalRequestsCount:      0,
				TotalRequestsPercentage: 0,
			}
		}
		tmp[date].TotalRequestsCount++
		protocolsSet[log.Request.ProtocolVersion] = struct{}{}
		stats.ResponseCodes[log.Status]++
	}
	if stats.totalRequestsCount == 0 {
		stats.average = 0
	} else {
		stats.average /= float64(stats.totalRequestsCount)
	}
	for name, cnt := range tmpResources {
		stats.Resources = append(stats.Resources, ResourceData{
			ResourceName:  name,
			ResourceCount: cnt,
		})
	}
	slices.Sort(sizes)
	pos := float64(len(sizes)-1) * 0.95
	intPart := int(pos)
	if intPart >= len(sizes) {
		stats.p95 = 0
	} else if intPart+1 == len(sizes) {
		stats.p95 = float64(sizes[intPart])
	} else {
		stats.p95 = float64(sizes[intPart]) + (pos-float64(intPart))*float64(sizes[intPart+1]-sizes[intPart])
	}
	sort.Slice(stats.Resources, func(i, j int) bool {
		return stats.Resources[i].ResourceCount > stats.Resources[j].ResourceCount
	})
	stats.Resources = stats.Resources[:min(10, len(stats.Resources))]
	for _, data := range tmp {
		stats.RequestsPerDate = append(stats.RequestsPerDate, *data)
		stats.RequestsPerDate[len(stats.RequestsPerDate)-1].TotalRequestsPercentage =
			float64(data.TotalRequestsCount) / float64(stats.totalRequestsCount) * 100.0
	}
	stats.uniqueProtocols = make([]string, 0, len(protocolsSet))
	for data := range protocolsSet {
		stats.uniqueProtocols = append(stats.uniqueProtocols, data)
	}
	return stats, nil
}
