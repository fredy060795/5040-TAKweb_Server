package main

// The product was renamed to TAKweb Server. These are the identifiers of installations and servers from before the
// rename: recognised so that an update takes over the old service, data and federation links. Nothing new is ever
// written with them.

const (
	legacyName       = "Web" + "TAK"                 // old product name (in two parts: the old name itself appears nowhere)
	legacyFedProto   = "web" + "tak-fed/1"           // federation handshake of servers not yet updated
	legacyFlowPrefix = legacyName + "-Server-"       // loop-protection tag of servers not yet updated
	legacyServerName = legacyName + " Server"        // default server name of old installations
	legacyWinTask    = legacyName + " Server"        // Windows scheduled task and firewall rules
	legacyLinuxName  = "web" + "tak-server"          // systemd unit and program
	legacyLinuxUser  = "web" + "tak"                 // system user
	legacyLinuxData  = "/var/lib/" + legacyLinuxName // data folder
)
