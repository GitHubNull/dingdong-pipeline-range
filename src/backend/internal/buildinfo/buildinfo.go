package buildinfo

// Mode is injected at release build time via -ldflags "-X ...Mode=prod".
var Mode = "dev"

func IsProd() bool { return Mode == "prod" }

func Profile() string {
	if IsProd() {
		return "prod"
	}
	return "dev"
}
