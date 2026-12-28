package main

import "strings"

// The tables of validate.c

type keyDef struct {
	kind       string // s string, ls localestring, b boolean, sl, rl, lsl lists
	deprecated bool
	kde        bool // reserved for KDE
	handle     func(v *validator, key, value string)
}

var types = map[string]struct{ deprecated, kde bool }{
	"Application": {false, false},
	"Link":        {false, false},
	"Directory":   {false, false},
	"Service":     {false, true},
	"ServiceType": {false, true},
	"FSDevice":    {false, true},
	"MimeType":    {true, false},
}

var desktopKeys map[string]keyDef

var actionKeys map[string]keyDef

func initDesktopKeys() {
	desktopKeys = map[string]keyDef{
		"Type":                   {"s", false, false, (*validator).handleType},
		"Version":                {"s", false, false, (*validator).handleVersion},
		"Name":                   {"ls", false, false, nil},
		"GenericName":            {"ls", false, false, nil},
		"NoDisplay":              {"b", false, false, nil},
		"Comment":                {"ls", false, false, (*validator).handleComment},
		"Icon":                   {"ls", false, false, (*validator).handleIcon},
		"Hidden":                 {"b", false, false, nil},
		"OnlyShowIn":             {"sl", false, false, (*validator).handleShowIn},
		"NotShowIn":              {"sl", false, false, (*validator).handleShowIn},
		"TryExec":                {"s", false, false, (*validator).handleForApplication},
		"Exec":                   {"s", false, false, (*validator).handleDesktopExec},
		"Path":                   {"s", false, false, (*validator).handlePath},
		"Terminal":               {"b", false, false, (*validator).handleForApplication},
		"MimeType":               {"sl", false, false, (*validator).handleMime},
		"Categories":             {"sl", false, false, (*validator).handleCategories},
		"StartupNotify":          {"b", false, false, (*validator).handleForApplication},
		"StartupWMClass":         {"s", false, false, (*validator).handleForApplication},
		"URL":                    {"s", false, false, (*validator).handleForLink},
		"Keywords":               {"lsl", false, false, (*validator).handleKeywords},
		"Actions":                {"sl", false, false, (*validator).handleActions},
		"Implements":             {"sl", false, false, (*validator).handleImplements},
		"DBusActivatable":        {"b", false, false, (*validator).handleDBusActivatable},
		"PrefersNonDefaultGPU":   {"b", false, false, nil},
		"SingleMainWindow":       {"b", false, false, nil},
		"ServiceTypes":           {"s", false, true, nil},
		"DocPath":                {"s", false, true, nil},
		"InitialPreference":      {"s", false, true, nil},
		"Dev":                    {"s", false, true, (*validator).handleDev},
		"FSType":                 {"s", false, true, (*validator).handleForFSDevice},
		"MountPoint":             {"s", false, true, (*validator).handleDev},
		"ReadOnly":               {"b", false, true, (*validator).handleForFSDevice},
		"UnmountIcon":            {"s", false, true, (*validator).handleForFSDevice},
		"Protocols":              {"s", true, false, nil},
		"Extensions":             {"s", true, false, nil},
		"BinaryPattern":          {"s", true, false, nil},
		"MapNotify":              {"s", true, false, nil},
		"Patterns":               {"rl", true, false, (*validator).handleForMimeType},
		"DefaultApp":             {"s", true, false, (*validator).handleForMimeType},
		"MiniIcon":               {"s", true, false, nil},
		"TerminalOptions":        {"s", true, false, nil},
		"Encoding":               {"s", true, false, (*validator).handleEncoding},
		"SwallowTitle":           {"ls", true, false, nil},
		"SwallowExec":            {"s", true, false, nil},
		"SortOrder":              {"sl", true, false, nil},
		"FilePattern":            {"rl", true, false, nil},
		"X-KDE-RunOnDiscreteGpu": {"b", true, false, nil},
		"AutostartCondition":     {"s", false, false, (*validator).handleAutostartCondition},
	}
}

func initActionKeys() {
	actionKeys = map[string]keyDef{
		"Name":       {"ls", false, false, nil},
		"Icon":       {"ls", false, false, (*validator).handleIcon},
		"OnlyShowIn": {"sl", true, false, (*validator).handleShowIn},
		"NotShowIn":  {"sl", true, false, (*validator).handleShowIn},
		"Exec":       {"s", false, false, (*validator).handleExec},
	}
}

var (
	desktopRequired = []string{"Type", "Name"}
	actionRequired  = []string{"Name"}
)

var showInRegistered = set(`Budgie COSMIC Cinnamon DDE EDE Endless Enlightenment GNOME GNOME-Classic GNOME-Flashback KDE LXDE LXQt MATE Old Pantheon Phosh ROX Razor TDE Unity XFCE`)

func set(words string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(words) {
		m[w] = true
	}
	return m
}

var autostartConditions = map[string]struct {
	firstArgs []string
	further   int // number of further arguments
}{
	"GNOME":     {nil, 1},
	"GNOME3":    {[]string{"if-session", "unless-session"}, 1},
	"GSettings": {nil, 2},
}

// name|flags|required|suggested, as in the Desktop Menu Specification.
// Flags: m main category, o needs OnlyShowIn, d deprecated. Alternatives are
// separated by blanks, categories that are needed together by ";".
const categoryTable = `
AudioVideo|m||
Audio|m|AudioVideo|
Video|m|AudioVideo|
Development|m||
Education|m||
Game|m||
Graphics|m||
HealthFitness|m||
Network|m||
Office|m||
Science|m||
Settings|m||
System|m||
Utility|m||
Audio|||Development
Video|||Development
Building|||Development
Debugger|||Development
IDE|||Development
GUIDesigner|||Development
Profiling|||Development
RevisionControl|||Development
Translation|||Development
Calendar|||Office
ContactManagement|||Office
Database|||Office Development AudioVideo
Dictionary|||Office TextTools
Chart|||Office
Email|||Office Network
Finance|||Office
FlowChart|||Office
PDA|||Office
ProjectManagement|||Office Development
Presentation|||Office
Spreadsheet|||Office
WordProcessor|||Office
2DGraphics|||Graphics
VectorGraphics|||Graphics;2DGraphics
RasterGraphics|||Graphics;2DGraphics
3DGraphics|||Graphics
Scanning|||Graphics
OCR|||Graphics;Scanning
Photography|||Graphics Office
Publishing|||Graphics Office
Viewer|||Graphics Office
TextTools|||Utility
DesktopSettings|||Settings
HardwareSettings|||Settings
Printing|||HardwareSettings;Settings
PackageManager|||Settings
Dialup|||Network
InstantMessaging|||Network
Chat|||Network
IRCClient|||Network
Feed|||Network
FileTransfer|||Network
HamRadio|||Network Audio
News|||Network
P2P|||Network
RemoteAccess|||Network
Telephony|||Network
TelephonyTools|||Utility
VideoConference|||Network
WebBrowser|||Network
WebDevelopment|||Network Development
Midi|||AudioVideo;Audio
Mixer|||AudioVideo;Audio
Sequencer|||AudioVideo;Audio
Tuner|||AudioVideo;Audio
TV|||AudioVideo;Video
AudioVideoEditing|||Audio Video AudioVideo
Player|||Audio Video AudioVideo
Recorder|||Audio Video AudioVideo
DiscBurning|||Audio Video AudioVideo
ActionGame|||Game
AdventureGame|||Game
ArcadeGame|||Game
BoardGame|||Game
BlocksGame|||Game
CardGame|||Game
KidsGame|||Game
LogicGame|||Game
RolePlaying|||Game
Shooter|||Game
Simulation|||Game
SportsGame|||Game
StrategyGame|||Game
GameTool|||Game
LauncherStore|||Game
Art|||Education Science
Construction|||Education Science
Music|||AudioVideo Education
Languages|||Education Science
ArtificialIntelligence|||Education Science
Astronomy|||Education Science
Biology|||Education Science
Chemistry|||Education Science
ComputerScience|||Education Science
DataVisualization|||Education Science
Economy|||Education Science
Electricity|||Education Science
Geography|||Education Science
Geology|||Education Science
Geoscience|||Education Science
History|||Education Science
Humanities|||Education Science
ImageProcessing|||Education Science
Literature|||Education Science
Maps|||Education Science Utility
Math|||Education Science
NumericalAnalysis|||Education;Math Science;Math
MedicalSoftware|||Education Science
Physics|||Education Science
Robotics|||Education Science
Spirituality|||Education Science Utility
Sports|||Education Science
ParallelComputing|||Education;ComputerScience Science;ComputerScience
Amusement|||
Archiving|||Utility
Compression|||Utility;Archiving
Electronics|||
Emulator|||System Game
Engineering|||
FileTools|||Utility System
FileManager|||System;FileTools
TerminalEmulator|||System
Filesystem|||System
Monitor|||System Network
Security|||Settings System
Accessibility|||Settings Utility
Calculator|||Utility
Clock|||Utility
TextEditor|||Utility
Documentation|||
Adult|||
Core|||
COSMIC|||
KDE|||Qt
GNOME|||GTK
Phosh|||GTK
XFCE|||GTK
DDE|||Qt
LXQt|||Qt
GTK|||
Qt|||
Motif|||
Java|||
ConsoleOnly|||
Exercise|||HealthFitness
Medication|||HealthFitness
Mindfulness|||HealthFitness
Nutrition|||HealthFitness
CareProvider|||HealthFitness
Sleep|||HealthFitness
Screensaver|o||
TrayIcon|o||
Applet|o||
Shell|o||
Application|d||
Applications|d||
`

type category struct {
	flags              string
	requires, suggests []string
}

var categories = map[string]category{}

func init() {
	initDesktopKeys()
	initActionKeys()
	for _, line := range strings.Split(strings.TrimSpace(categoryTable), "\n") {
		f := strings.Split(line, "|")
		// The first entry of a name counts (Audio and Video are listed twice)
		if _, seen := categories[f[0]]; !seen {
			categories[f[0]] = category{f[1], strings.Fields(f[2]), strings.Fields(f[3])}
		}
	}
}
