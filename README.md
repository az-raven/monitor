# Monitor

Stupid-simple single-URL monitoring system. Not intended for "real" "production" use,
just a handy utility to throw up quickly to stay aware of things in the background.

Again: This is by no means well-architected, it's just meant as something simple and easy
to set up. Don't blame me if it blows up in your face somehow.

> [!note]
> Note: You will have to give the page focus when it first loads and/or allow
> autoplay through your browser for the sound to work, as it's done using the
> `audio` element's `autoplay` attribute.

## Deployment
There are a handful of different ways to deploy this system.

### Docker Compose
There is an example compose file located in [/example.compose.yml](https://github.com/az-raven/monitor/blob/main/example.compose.yml).
You can easily create an instance of monitor by copying this file to `compose.yml`, editing it as needed, and running `docker compose up`.
To shut down the instance, use `docker compose down`, and to clean up the images associated with it you can use `docker compose down --rmi=all`.

For example, if the website you are monitoring is `example.org` (as opposed to `example.com`):
```bash
curl -o compose.yml https://raw.githubusercontent.com/az-raven/monitor/refs/heads/main/example.compose.yml

# in reality, you would want to manually edit the compose.yml file to adjust all the environment variables to your needs
sed -i s/example.com/example.org/ compose.yml

docker compose up -d

# you should now be able to access the instance at http://localhost:8080, or whatever port / listen address you specified
# in the compose.yml environment variables
```

### Direct from Binary
Deploying an instance of monitor from a binary release is also pretty straightforward. Download the release for your platform
from the [releases](https://github.com/az-raven/monitor/releases) page, copy it to your target (if needed) with scp or something,
and set up a systemd service or similar to run the binary with the working directory set to its own location (so it can access
`static` and `templates`). You'll also want to make sure that however you execute the binary sets up the environment variables
how you want them. If you just want to run the binary without a service or anything, here's how:

```bash
# if needed
chmod +x ./monitor

# change to however you want things to be configured
export MONITOR_URL="https://example.com"
export MONITOR_LISTEN_ADDRESS=":8080"
export MONITOR_TITLE="example.com"
export MONITOR_CHECK_INTERVAL="10"
export MONITOR_BROWSER_REFRESH_INTERVAL="5"
export MONITOR_USE_SOUND="0"
export GIN_MODE="release"

# run the binary
./monitor
```

### From Source
Check out a copy of the source, set up your environment variables how you want them, and use `go build .` or `go run`. Pretty simple.

```bash
# clone repo and move into that directory
git clone https://github.com/az-raven/monitor.git
cd monitor

# change to however you want things to be configured
export MONITOR_URL="https://example.com"
export MONITOR_LISTEN_ADDRESS=":8080"
export MONITOR_TITLE="example.com"
export MONITOR_CHECK_INTERVAL="10"
export MONITOR_BROWSER_REFRESH_INTERVAL="5"
export MONITOR_USE_SOUND="0"
export GIN_MODE="release"

# build and run it
go run .

# alternatively, build and run separately
go build -o ./monitor .
chmod +x ./monitor
./monitor
```

### Plain Docker
While I do not recommend it, you can also manually create a container using the built images using `docker run`, like so:

```bash
# edit environment variables and port mappings to suit your needs
docker run -e "MONITOR_URL=https://example.com" -p 8080:8080 ghcr.io/az-raven/monitor
```

## Configuration

Three config variables:
- `MONITOR_URL`: The full (i.e including protocol and route) URL to monitor. **Required**, no default specified.
- `MONITOR_LISTEN_ADDRESS`: The address to listen at. Defaults to `:8080`.
- `MONITOR_TITLE`: The name of whatever you're monitoring, e.g "My API." Defaults to `Service`.
- `MONITOR_CHECK_INTERVAL`: The (whole) number of seconds between each time the service is polled *by the server*. Defaults to `5` seconds.
- `MONITOR_BROWSER_REFRESH_INTERVAL`: The (whole) number of seconds given to the browser in the
`Refresh` header, which should roughly correspond to how often the page refreshes. Defaults to `5` seconds.
- `MONITOR_USE_SOUND`: Whether or not to use the alarm sound when the service is down. Any value except `1` will not use sound. You can find the sound in `/static/down.wav` to listen to it first. Defaults to `0`.