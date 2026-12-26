package daemon

import "github.com/its-haze/aion-rpc/pkg/constants"

// discordProcessNames decide whether Discord is running before an IPC
// connect. Forks count: arRPC serves the same pipe.
var discordProcessNames = []string{
	constants.DiscordProcessName,
	constants.DiscordPTBProcessName,
	constants.DiscordCanaryProcessName,
	constants.DiscordDevelopmentProcessName,
	constants.VesktopProcessName,
	constants.LegcordProcessName,
	constants.ArmCordProcessName,
}

var aionProcessNames = []string{constants.AionProcessName}
