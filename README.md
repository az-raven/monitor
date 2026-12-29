# Monitor

Stupid-simple single-URL monitoring system. Not intended for "real" "production" use,
just a handy utility to throw up quickly to stay aware of things in the background.

Again: This is by no means well-architected, it's just meant as something simple and easy
to set up. Don't blame me if it blows up in your face somehow.

> [!note]
> Note: You will have to give the page focus when it first loads and/or allow
> autoplay through your browser for the sound to work, as it's done using the
> `audio` element's `autoplay` attribute.

## Configuration

Three config variables:
- `MONITOR_URL`: The full (i.e including protocol and route) URL to monitor. **Required**, no default specified.
- `MONITOR_LISTEN_ADDRESS`: The address to listen at. Defaults to `:8080`.
- `MONITOR_TITLE`: The name of whatever you're monitoring, e.g "My API." Defaults to `Service`.
- `MONITOR_CHECK_INTERVAL`: The (whole) number of seconds between each time the service is polled *by the server*. Defaults to `5` seconds.
- `MONITOR_BROWSER_REFRESH_INTERVAL`: The (whole) number of seconds given to the browser in the
`Refresh` header, which should roughly correspond to how often the page refreshes. Defaults to `5` seconds.
- `MONITOR_USE_SOUND`: Whether or not to use the alarm sound when the service is down. Any value except `1` will not use sound. You can find the sound in `/static/down.wav` to listen to it first. Defaults to `0`.