package ipLogCounter

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

type Log struct {
	Time string `json:"time"`
	Ip   string `json:"ip"`
	Url  string `json:"url"`
}
type IpLogStat struct {
	fileLog string
	fileRes string

	statIp map[string]int
}

func NewIpLogStat(fileLog, fileRes string) (*IpLogStat, error) {
	if fileLog == "" || fileRes == "" {
		return nil, errors.New("fileLog or fileRes is empty")
	}

	return &IpLogStat{
		fileLog: fileLog,
		fileRes: fileRes,

		statIp: make(map[string]int),
	}, nil
}

func (i IpLogStat) calculate() {
	file, err := os.OpenFile("./data/"+i.fileLog, os.O_RDONLY, 0755)
	if err != nil && os.IsNotExist(err) {
		fmt.Println("Access log does not exist")
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var log Log

		s := scanner.Text()

		err := json.Unmarshal([]byte(s), &log)
		if err != nil {
			fmt.Println(err)
		}

		i.statIp[log.Ip]++
	}
}

func (i IpLogStat) WriteToFile() {
	i.calculate()

	fileResultIp, err := os.Create("./data/" + i.fileRes)
	if err != nil && os.IsNotExist(err) {
		fmt.Println("Access log does not exist")
		return
	}
	defer fileResultIp.Close()

	for ip, count := range i.statIp {
		_, err := fileResultIp.WriteString(fmt.Sprintf("%s %d\n", ip, count))
		if err != nil {
			fmt.Println(err)
		}
	}
}
