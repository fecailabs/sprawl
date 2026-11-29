package banner

const art = `                                   __
   _________  _________ __      __/ /
 / ___/ __ \/ ___/ __ ` + "`" + `/ | /| / / /
 (__  ) /_/ / /  / /_/ /| |/ |/ / /
/____/ .___/_/   \__,_/ |__/|__/_/
    /_/`

const tagline = "github.com/fecailabs"

func Render(version string, color bool) string {
	if color {
		return "\n\x1b[32;1m" + art + "\x1b[0m  \x1b[90mv" + version + "\x1b[0m\n\n\t\t\x1b[90m" + tagline + "\x1b[0m\n"
	}
	return "\n" + art + "  v" + version + "\n\n\t\t" + tagline + "\n"
}
