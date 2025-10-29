package logger

import (
	"encoding/json"
	cnt "filestorage/constants"
	"fmt"
	"path/filepath"
	"time"

	"gopkg.in/natefinch/lumberjack.v2"
	"github.com/Zillaforge/toolkits/mviper"
)

type TriggerType string

func NewAccessParams() *AccessFormatterParams {
	p := new(AccessFormatterParams)
	p.CloudInfraLogType = "json"
	p.Source.IP = mviper.GetString("filestorage.logger.access_log.default_source_ip")
	p.Action.Time = time.Now().Format(RFC3339Milli)
	p.Service.ID = cnt.GetAccessLoggerServiceIDStr()
	p.Service.Name = cnt.Kind
	p.Meta.Location = mviper.GetString("location_id")
	p.Meta.HostName = mviper.GetString("host_id")
	p.Meta.AvailabilityDistrict = mviper.GetString("filestorage.scopes.availability_district")
	return p
}

func InitAccessLogger(fileName string) {
	_accessLoggerMap[fileName] = &lumberjack.Logger{
		Filename:   filepath.Join(mviper.GetString("filestorage.logger.access_log.path"), fileName),
		MaxSize:    mviper.GetInt("filestorage.logger.access_log.max_size"),    // MB
		MaxBackups: mviper.GetInt("filestorage.logger.access_log.max_backups"), // how many backup for log file.
		MaxAge:     mviper.GetInt("filestorage.logger.access_log.max_age"),
		Compress:   mviper.GetBool("filestorage.logger.access_log.compress"),
	}
}

func ftpWriter(p *AccessFormatterParams, fileName string) {
	accessMarshal, _ := json.Marshal(p)
	go _accessLoggerMap[fileName].Write([]byte(fmt.Sprintf("%s\n", accessMarshal)))
}
