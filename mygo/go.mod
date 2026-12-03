module github.com/version-fox/vfox-plus/mygo

go 1.27.4

require (
	// Reads the .vfox.toml of a project as vfox does, which reads it with the
	// same library (MIT; see docs/en/dev/architecture.md#dependencies).
	github.com/BurntSushi/toml v1.6.0
	github.com/ebitengine/purego v0.11.3
	github.com/egoist/mygo v0.11.1
	github.com/godbus/dbus/v5 v5.2.4
	// Reads the QR code of a picture for the phone app to pair with (MIT; see
	// docs/en/dev/architecture.md#dependencies).
	github.com/makiuchi-d/gozxing v0.1.2-0.20250720151325-95e256b768ac
	// Encodes the pairing link of the settings as a QR code for the phone app
	// to scan (MIT; see docs/en/dev/architecture.md#dependencies).
	github.com/skip2/go-qrcode v0.0.0-20200617195104-da1b6568686e
	// The SSH servers of the tests, which the OpenSSH client of each system
	// signs in to; the application never builds it (BSD; same section of the
	// architecture).
	golang.org/x/crypto v0.59.0
	// Cross-process task lock on Windows, where the standard syscall
	// package has no file locking (BSD; same section of the architecture).
	golang.org/x/sys v0.50.0
)

require (
	github.com/go-text/typesetting v0.3.5 // indirect
	golang.org/x/image v0.48.0 // indirect
	golang.org/x/net v0.62.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	golang.org/x/xerrors v0.0.0-20200804184101-5ec99f83aff1 // indirect
)
