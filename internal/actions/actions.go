// Package actions defines stable action name constants used across the CLI and,
// in the future, the hosted agent. Action names must be stable identifiers so
// the hosted platform can create structured jobs that reference them.
package actions

const (
	// User actions.
	UserAdd          = "user.add"
	UserRemove       = "user.remove"
	UserGrantSudo    = "user.grant_sudo"
	UserRevokeSudo   = "user.revoke_sudo"
	UserSetGroups    = "user.set_groups"
	UserAddGroups    = "user.add_groups"
	UserRemoveGroups = "user.remove_groups"
	UserSetShell     = "user.set_shell"
	UserLock         = "user.lock"
	UserUnlock       = "user.unlock"
	UserSessions     = "user.sessions"
	UserLogout       = "user.logout"
	UserInfo         = "user.info"
	UserList         = "user.list"

	// SSH key actions.
	SSHKeyAdd    = "ssh_key.add"
	SSHKeyRemove = "ssh_key.remove"
	SSHKeyList   = "ssh_key.list"
	SSHKeyInfo   = "ssh_key.info"

	// SSH config actions.
	SSHConfigShow              = "ssh.config.show"
	SSHConfigSetPort           = "ssh.config.set_port"
	SSHConfigSetTimeout        = "ssh.config.set_timeout"
	SSHConfigDisableRootLogin  = "ssh.config.disable_root_login"
	SSHConfigEnableRootLogin   = "ssh.config.enable_root_login"
	SSHConfigDisablePasswdAuth = "ssh.config.disable_password_auth"
	SSHConfigEnablePasswdAuth  = "ssh.config.enable_password_auth"
	SSHReload                  = "ssh.reload"
	SSHRestart                 = "ssh.restart"

	// Package actions.
	PackageInstall  = "package.install"
	PackageRemove   = "package.remove"
	PackageUpdate   = "package.update"
	PackageUpgrade  = "package.upgrade"
	PackageUpgrades = "package.upgrades"
	PackageSearch   = "package.search"
	PackageInfo     = "package.info"
	PackageList     = "package.list"

	PackageAutoUpdatesStatus  = "package.auto-updates.status"
	PackageAutoUpdatesEnable  = "package.auto-updates.enable"
	PackageAutoUpdatesDisable = "package.auto-updates.disable"

	// Service (systemd) actions.
	ServiceStart   = "service.start"
	ServiceStop    = "service.stop"
	ServiceRestart = "service.restart"
	ServiceReload  = "service.reload"
	ServiceEnable  = "service.enable"
	ServiceDisable = "service.disable"
	ServiceStatus  = "service.status"

	// Cron actions.
	CronAdd     = "cron.add"
	CronRemove  = "cron.remove"
	CronModify  = "cron.modify"
	CronList    = "cron.list"
	CronInfo    = "cron.info"
	CronEnable  = "cron.enable"
	CronDisable = "cron.disable"
	CronRun     = "cron.run"

	// Daemon actions.
	DaemonAdd     = "daemon.add"
	DaemonRemove  = "daemon.remove"
	DaemonModify  = "daemon.modify"
	DaemonStart   = "daemon.start"
	DaemonStop    = "daemon.stop"
	DaemonRestart = "daemon.restart"
	DaemonStatus  = "daemon.status"
	DaemonList    = "daemon.list"
	DaemonInfo    = "daemon.info"
	DaemonLogs    = "daemon.logs"
	DaemonInstall = "daemon.install"

	// Project actions.
	ProjectAdd     = "project.add"
	ProjectRemove  = "project.remove"
	ProjectModify  = "project.modify"
	ProjectList    = "project.list"
	ProjectInfo    = "project.info"
	ProjectEnable  = "project.enable"
	ProjectDisable = "project.disable"
	ProjectReload  = "project.reload"

	// Web actions.
	WebInstall = "web.install"
	WebTest    = "web.test"
	WebReload  = "web.reload"
	WebRestart = "web.restart"
	WebIPShow  = "web.ip.show"
	WebIPSet   = "web.ip.set"
	WebIPClear = "web.ip.clear"

	// SSL actions.
	SSLInstall = "ssl.install"
	SSLAdd     = "ssl.add"
	SSLAdopt   = "ssl.adopt"
	SSLRemove  = "ssl.remove"
	SSLRenew   = "ssl.renew"
	SSLStatus  = "ssl.status"

	// MySQL actions.
	MySQLConfigSet         = "mysql.config_set"
	MySQLConfigShow        = "mysql.config_show"
	MySQLTest              = "mysql.test"
	MySQLStatus            = "mysql.status"
	MySQLInstall           = "mysql.install"
	MySQLResetRootPassword = "mysql.reset_root_password"
	MySQLDBAdd             = "mysql.database.add"
	MySQLDBRemove          = "mysql.database.remove"
	MySQLDBList            = "mysql.database.list"
	MySQLUserAdd           = "mysql.user.add"
	MySQLUserRemove        = "mysql.user.remove"
	MySQLUserList          = "mysql.user.list"
	MySQLUserInfo          = "mysql.user.info"
	MySQLUserPassword      = "mysql.user.password"
	MySQLGrant             = "mysql.grant"
	MySQLRevoke            = "mysql.revoke"
	MySQLRemoteEnable      = "mysql.remote.enable"
	MySQLRemoteDisable     = "mysql.remote.disable"
	MySQLRemoteStatus      = "mysql.remote.status"

	// Cache actions.
	CacheInstall = "cache.install"
	CacheRemove  = "cache.remove"
	CacheStart   = "cache.start"
	CacheStop    = "cache.stop"
	CacheRestart = "cache.restart"
	CacheStatus  = "cache.status"
	CacheConfig  = "cache.config"

	// Firewall actions.
	FirewallStatus        = "firewall.status"
	FirewallInstall       = "firewall.install"
	FirewallEnable        = "firewall.enable"
	FirewallDisable       = "firewall.disable"
	FirewallAllow         = "firewall.allow"
	FirewallDeny          = "firewall.deny"
	FirewallAllowIP       = "firewall.allow_ip"
	FirewallDenyIP        = "firewall.deny_ip"
	FirewallRuleList      = "firewall.rule.list"
	FirewallRuleRm        = "firewall.rule.remove"
	FirewallRemoveService = "firewall.remove.service"
	FirewallRemovePort    = "firewall.remove.port"
	FirewallDefaults      = "firewall.defaults"
	FirewallDefaultsSet   = "firewall.defaults.set"
	FirewallPing          = "firewall.ping"

	// Repository actions.
	RepoEnable = "repo.enable"

	// Server info actions.
	ServerStatus         = "server.status"
	ServerCPU            = "server.cpu"
	ServerMemory         = "server.memory"
	ServerDisk           = "server.disk"
	ServerLoad           = "server.load"
	ServerServices       = "server.services"
	ServerReboot         = "server.reboot"
	ServerRebootRequired = "server.reboot-required"

	// Doctor / version.
	DoctorCheck = "doctor.check"
	VersionShow = "version.show"

	// Self-update.
	SelfUpdate = "self.update"

	// Config actions.
	ConfigShow   = "config.show"
	ConfigGet    = "config.get"
	ConfigSet    = "config.set"
	ConfigAdd    = "config.add"
	ConfigRemove = "config.remove"
	ConfigReset  = "config.reset"

	// Plugin actions.
	PluginList    = "plugin.list"
	PluginInfo    = "plugin.info"
	PluginSearch  = "plugin.search"
	PluginInstall = "plugin.install"
	PluginUpdate  = "plugin.update"
	PluginRemove  = "plugin.remove"

	// Project inspect and service actions.
	ProjectInspect        = "project.inspect"
	ProjectServiceRestart = "project.service.restart"
	ProjectServiceReload  = "project.service.reload"

	// Project redirect actions.
	ProjectRedirectList   = "project.redirect.list"
	ProjectRedirectAdd    = "project.redirect.add"
	ProjectRedirectModify = "project.redirect.modify"
	ProjectRedirectRemove = "project.redirect.remove"

	// Project vhost actions.
	ProjectVhostAdd    = "project.vhost.add"
	ProjectVhostRemove = "project.vhost.remove"

	// Project runtime actions.
	ProjectRuntimeSet = "project.runtime.set"
)
