package constants

import (
	"fmt"

	"github.com/its-haze/aion-rpc/internal/version"
)

const (
	// AppName is the product name shown in the window, the tray and the installer.
	AppName = "Aion RPC"

	// DiscordAppIDDefault is the app's own entry in Discord's developer portal.
	DiscordAppIDDefault = "1584228856884109437"

	// DiscordAppIDNyerk is the shugo-flavoured alternative.
	DiscordAppIDNyerk = "1584230616994685133"

	// DefaultUpdateInterval throttles presence writes, in milliseconds.
	DefaultUpdateInterval = 1500

	// Process Names
	DiscordProcessName            = "Discord.exe"
	DiscordPTBProcessName         = "DiscordPTB.exe"
	DiscordCanaryProcessName      = "DiscordCanary.exe"
	DiscordDevelopmentProcessName = "DiscordDevelopment.exe"

	// Third-party Discord clients that serve the RPC pipe themselves, via arRPC.
	VesktopProcessName = "Vesktop.exe"
	LegcordProcessName = "Legcord.exe"
	ArmCordProcessName = "ArmCord.exe"

	// AionProcessName is the game itself. Nothing runs until it does.
	AionProcessName = "AION2.exe"
)

// DiscordApps are the ready-made Discord applications, by the name each one
// puts on a profile.
var DiscordApps = map[string]string{
	"Aion 2":  DiscordAppIDDefault,
	"Nyerk 2": DiscordAppIDNyerk,
}

// SmallText is the credit shown when hovering the app's own icon.
// Built at load time so the tooltip reports the running build, not a literal.
var SmallText = fmt.Sprintf("its-haze/aion-rpc @Github.com (%s)", version.Version())
