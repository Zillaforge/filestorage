package configs

import (
	cnt "filestorage/constants"
	"math"

	tkCfg "github.com/Zillaforge/toolkits/configs"
	"github.com/Zillaforge/toolkits/mviper"
)

func init() {
	mviper.SetDefault("version", cnt.Version, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("kind", cnt.PascalCaseName, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("location_id", getLocation(), "-", tkCfg.TypeSystem, tkCfg.RegionLocal)
	mviper.SetDefault("host_id", getHostname(), "-", tkCfg.TypeSystem, tkCfg.RegionLocal)

	mviper.SetDefault("filestorage.developer", true, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("filestorage.instance", cnt.PascalCaseName, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)

	// http
	mviper.SetDefault("filestorage.http.host", "0.0.0.0:8106", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.http.access_control.allow_origins", []string{"*"}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.http.access_control.allow_credentials", true, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.http.access_control.allow_headers", []string{"Origin", "Content-Length", "Content-Type", "Authorization"}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.http.access_control.allow_methods", []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.http.access_control.expose_headers", []string{"host-id", "version-id", "location-id"}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// grpc
	mviper.SetDefault("filestorage.grpc.host", "0.0.0.0:5106", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("filestorage.grpc.unix_socket.path", "/run/FileStorage.sock", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.grpc.unix_socket.conn_count", 20, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.grpc.write_buffer_size", 32*1024, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.grpc.read_buffer_size", 32*1024, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.grpc.max_receive_message_size", 1024*1024*4, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.grpc.max_send_message_size", math.MaxInt32, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.grpc.hosts", []string{"127.0.0.1:5106"}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.grpc.conn_per_host", 3, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// tls
	mviper.SetDefault("filestorage.tls.enable", false, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.tls.cert_path", "/var/lib/ASUS/hcs/tls/cert.pem", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.tls.key_path", "/var/lib/ASUS/hcs/tls/cert-key.pem", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// tracer
	mviper.SetDefault("filestorage.tracer.enable", false, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.tracer.host", "http://127.0.0.1:14268/api/traces", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.tracer.timeout", 10, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// log
	// system-log
	mviper.SetDefault("filestorage.logger.system_log.path", "/var/log/ASUS/", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.logger.system_log.max_size", 100, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.logger.system_log.max_backups", 5, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.logger.system_log.max_age", 10, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.logger.system_log.compress", false, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.logger.system_log.mode", "error", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.logger.system_log.show_in_console", true, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	// access-log
	mviper.SetDefault("filestorage.logger.access_log.ftp.filename", "ftp_access.log", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.logger.access_log.sftp.filename", "sftp_access.log", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.logger.access_log.path", "/var/log/ASUS/", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.logger.access_log.max_size", 100, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.logger.access_log.max_backups", 5, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.logger.access_log.max_age", 10, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.logger.access_log.compress", false, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.logger.access_log.default_source_ip", "127.0.0.1", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	// event-log
	mviper.SetDefault("filestorage.logger.event_consume_log.path", "/var/log/ASUS/", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.logger.event_consume_log.max_size", 100, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.logger.event_consume_log.max_backups", 5, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.logger.event_consume_log.max_age", 10, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.logger.event_consume_log.compress", false, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)

	// ftp
	mviper.SetDefault("filestorage.ftp.enable", false, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.ftp.port", 2021, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.ftp.root_path", "", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.ftp.tls.enable", false, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.ftp.tls.cert_path", "", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.ftp.tls.key_path", "", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.ftp.passive_mode.enable", false, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.ftp.passive_mode.public_ip", "127.0.0.1", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.ftp.passive_mode.passive_ports", "2122-2123", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)

	// sftp
	mviper.SetDefault("filestorage.sftp.enable", false, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.sftp.host", "0.0.0.0:2022", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.sftp.root_path", "/home/cloudstorage/tmp/data/", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.sftp.host_key_path", "/home/filestorage/tmp/id_rsa", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.sftp.account_by_extra", "", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)

	// system buckets
	mviper.SetDefault("filestorage.system_buckets", []string{}, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)

	// system folders
	mviper.SetDefault("filestorage.system_folders", []string{}, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)

	// access mode
	mviper.SetDefault("filestorage.scopes.access_mode", "rw", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.scopes.project_extra_key", "", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.scopes.availability_district", "default", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)

	// storage
	mviper.SetDefault("storage.provider", "mariadb", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("storage.auto_migrate", true, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.host", "mariadb-galera.pegasus-system:3306", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.account", "", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.password", "", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.name", "fs", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.timeout", 5, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.max_open_conns", 150, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.conn_max_lifetime", 10, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.max_idle_conns", 150, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// authentication
	mviper.SetDefault("authentication.service", "", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("authentication.ldap.host", "ldap://127.0.0.1:389", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("authentication.ldap.base_dn", "dc=cloud-infra,dc=asus,dc=com,dc=tw", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("authentication.ldap.search_by_extra_account", "", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("authentication.otp.enable", false, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("authentication.otp.rules", []interface{}{}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// services
	mviper.SetDefault("services", []interface{}{}, "-", tkCfg.TypeLocal, tkCfg.RegionGlobal)
	// Event consume
	mviper.SetDefault("event_consume.service", "", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("event_consume.channels", []interface{}{}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// cryptography
	mviper.SetDefault("filestorage.cryptography.support_type", []string{}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.cryptography.default_type", "", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.cryptography.default_encrypted", "", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// bucket acl
	mviper.SetDefault("filestorage.default_bucket_acls", []string{"authenticated_users:full_control"}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.role_acls.tenant_admin", []string{""}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.role_acls.tenant_owner", []string{""}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.role_acls.bucket_creator", []string{""}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("filestorage.use_default_bucket_acls", false, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// plugins
	mviper.SetDefault("event_publish.plugins", []interface{}{}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
}
