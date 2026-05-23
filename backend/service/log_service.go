package service

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"hh_eap_simualator/secs"
)
const maxDownloadDays = 30
const maxDownloadSize = 200 * 1024 * 1024

var dateRe = regexp.MustCompile(`^(\d{4})(\d{2})(\d{2})$`)

func getLogFiles(engineName string) ([]string, error) {
	engineDir := filepath.Join(secs.LogBaseDir, engineName)
	entries, err := os.ReadDir(engineDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var files []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasSuffix(name, ".log") {
			files = append(files, name)
		}
	}
	sort.Strings(files)
	return files, nil
}

func extractDateFromFilename(filename string) string {
	name := strings.TrimSuffix(filename, ".log")
	name = strings.TrimSuffix(name, "_raw")
	if len(name) < 8 {
		return ""
	}
	datePart := name[len(name)-8:]
	if !dateRe.MatchString(datePart) {
		return ""
	}
	return datePart[:4] + "-" + datePart[4:6] + "-" + datePart[6:]
}

func GetLogDates(engineName string) ([]string, error) {
	files, err := getLogFiles(engineName)
	if err != nil {
		return nil, err
	}

	dateSet := make(map[string]bool)
	for _, f := range files {
		if d := extractDateFromFilename(f); d != "" {
			dateSet[d] = true
		}
	}

	dates := make([]string, 0, len(dateSet))
	for d := range dateSet {
		dates = append(dates, d)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(dates)))
	return dates, nil
}

func GetLogInfo(engineName string, startDate, endDate string) (fileCount int, totalSize int64, err error) {
	start, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid start date")
	}
	end, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid end date")
	}

	if end.Sub(start).Hours()/24 > maxDownloadDays {
		return 0, 0, fmt.Errorf("date range exceeds %d days", maxDownloadDays)
	}

	files, err := getLogFiles(engineName)
	if err != nil {
		return 0, 0, err
	}

	for _, f := range files {
		fileDate := extractDateFromFilename(f)
		if fileDate == "" {
			continue
		}
		fd, err := time.Parse("2006-01-02", fileDate)
		if err != nil {
			continue
		}
		if (fd.Equal(start) || fd.After(start)) && (fd.Equal(end) || fd.Before(end)) {
			info, err := os.Stat(filepath.Join(secs.LogBaseDir, engineName, f))
			if err == nil {
				fileCount++
				totalSize += info.Size()
			}
		}
	}
	return fileCount, totalSize, nil
}

func DownloadLogs(writer io.Writer, engineName string, startDate, endDate string, raw bool) (filename string, err error) {
	start, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return "", fmt.Errorf("invalid start date")
	}
	end, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return "", fmt.Errorf("invalid end date")
	}

	if end.Sub(start).Hours()/24 > maxDownloadDays {
		return "", fmt.Errorf("date range exceeds %d days", maxDownloadDays)
	}

	files, err := getLogFiles(engineName)
	if err != nil {
		return "", err
	}

	var matchedFiles []string
	for _, f := range files {
		if raw && !strings.Contains(f, "_raw") {
			continue
		}
		if !raw && strings.Contains(f, "_raw") {
			continue
		}
		fileDate := extractDateFromFilename(f)
		if fileDate == "" {
			continue
		}
		fd, err := time.Parse("2006-01-02", fileDate)
		if err != nil {
			continue
		}
		if (fd.Equal(start) || fd.After(start)) && (fd.Equal(end) || fd.Before(end)) {
			matchedFiles = append(matchedFiles, f)
		}
	}

	if len(matchedFiles) == 0 {
		return "", fmt.Errorf("no log files found in selected range")
	}

	sort.Strings(matchedFiles)

	var totalSize int64
	for _, f := range matchedFiles {
		info, _ := os.Stat(filepath.Join(secs.LogBaseDir, engineName, f))
		if info != nil {
			totalSize += info.Size()
		}
	}
	if totalSize > maxDownloadSize {
		return "", fmt.Errorf("total size exceeds %s", formatSize(maxDownloadSize))
	}

	if len(matchedFiles) == 1 && startDate == endDate {
		f := matchedFiles[0]
		src, err := os.Open(filepath.Join(secs.LogBaseDir, engineName, f))
		if err != nil {
			return "", err
		}
		defer src.Close()
		_, err = io.Copy(writer, src)
		return f, err
	}

	suffix := ""
	if raw {
		suffix = "_raw"
	}
	zipFilename := fmt.Sprintf("%s_logs_%s%s.zip", engineName, strings.ReplaceAll(startDate, "-", ""), suffix)
	zw := zip.NewWriter(writer)
	defer zw.Close()

	for _, f := range matchedFiles {
		w, err := zw.Create(f)
		if err != nil {
			return "", err
		}
		src, err := os.Open(filepath.Join(secs.LogBaseDir, engineName, f))
		if err != nil {
			return "", err
		}
		_, err = io.Copy(w, src)
		src.Close()
		if err != nil {
			return "", err
		}
	}

	return zipFilename, nil
}

func formatSize(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(size)/float64(div), "KMGTPE"[exp])
}

func FormatSize(size int64) string {
	return formatSize(size)
}

func ParseInt(s string) int {
	v, _ := strconv.Atoi(s)
	return v
}
