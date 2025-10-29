package services

import (
	"reflect"

	cs "github.com/Zillaforge/cloudstorageclient/v2/cloudstorage"
	csUtil "github.com/Zillaforge/cloudstorageclient/v2/utility"
)

type CSInput struct {
	Name                    string
	Hosts, TLS, ConnPerHost interface{}
}

func UnmarshalCS(s map[string]interface{}) {
	if err := InitCS(&CSInput{
		Name:        s["name"].(string),
		Hosts:       s["hosts"],
		TLS:         s["tls"],
		ConnPerHost: s["connection_per_host"],
	}); err != nil {
		panic(err)
	}
}

func InitCS(input *CSInput) (err error) {
	const _defaultConn int = 3
	var _connection *cs.PoolHandler
	_connection, err = cs.New(cs.PoolProvider{
		Mode: cs.TCPMode,
		TCPProvider: cs.TCPProvider{
			Hosts: func(in interface{}) (output []string) {
				if in != nil {
					for _, host := range in.([]interface{}) {
						if reflect.TypeOf(host).Kind() == reflect.String {
							output = append(output, host.(string))
						}
					}
					return output
				}
				return []string{}
			}(input.Hosts),
			TLS: cs.TLSConfig{
				Enable: func(in map[string]interface{}) (output bool) {
					if in != nil &&
						in["enable"] != nil &&
						reflect.TypeOf(in["enable"]).Kind() != reflect.Bool {
						return in["enable"].(bool)
					}
					return false
				}(interface2map(input.TLS)),
				CertPath: func(in map[string]interface{}) (output string) {
					if in != nil &&
						in["cert_path"] != nil {
						return in["cert_path"].(string)
					}
					return ""
				}(interface2map(input.TLS)),
			},
			ConnPerHost: func(in interface{}) (output int) {
				if in != nil &&
					reflect.TypeOf(in).Kind() != reflect.Int {
					return in.(int)
				}
				return _defaultConn
			}(input.ConnPerHost),
		},
		RouteResponseType: csUtil.JSON,
	})
	if err != nil {
		return err
	}
	ServiceMap[input.Name] = &Service{
		Kind: _csKind,
		Conn: _connection,
	}
	cs.ReplaceGlobals(_connection)
	return nil
}
