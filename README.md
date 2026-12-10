# Nutragotchi kiosk

The browser game in [`kiosk/`](kiosk/) uses a local Go server and browser
interface to explore the nutravet products with Benny. Selecting a product
plays its associated animation and changes fictional support scores; the
scores are game mechanics, not health measurements or dosing guidance.
Optional pet stories teach the product range. It uses no internet connection,
external services, analytics, or persistent player data.

With Go 1.21 or later installed, run:

```sh
cd kiosk
go run .
```

Open <http://127.0.0.1:8080/> in Chrome. For a macOS kiosk, with the server
running, launch Chrome from Terminal:

```sh
open -na "Google Chrome" --args --kiosk http://127.0.0.1:8080/
```

The kiosk automatically returns to its welcome screen after two minutes without
touch, mouse clicks, or keyboard activity. It supports touch and mouse input.
To use another port, run `go run . -port 8081` and update the browser URL.
To build a standalone local server, run `go build -o nutravet-kiosk .`; the
browser files are embedded in the binary. The server binds to localhost only.
The logo is embedded from `kiosk/web/art/nutravet-logo.png`; update that file
and rebuild when the logo changes.
Keep the server running while the kiosk is in use. Chrome kiosk mode hides
normal browser controls but is not, by itself, a locked-down device; configure
macOS separately for unattended public use. Test the build and offline startup
on the actual kiosk device, including touch input.

Product descriptions are based on the wording supplied for this prototype and
must be checked by nutravet before use. The game is for product learning, not
diagnosis or treatment advice. The kiosk uses fox and environment artwork from
the original VPet project, including its Clover theme; obtain any necessary
permissions for branded/public use before distribution. See the original
[Pet the Fox](https://erodozer.itch.io/pet-the-fox).

Unused alternate character frames and the nutrabio tub artwork are retained
for possible future use.

Run the tests with `cd kiosk && go test ./...`.

Go examples: [`kiosk/pet.go`](kiosk/pet.go) uses a `switch` to route pet-care
actions, and [`kiosk/main_test.go`](kiosk/main_test.go) uses goroutines to
exercise concurrent API requests.
