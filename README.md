# XBTFX API Examples

Working code examples for the [XBTFX Trading API](https://console.xbtfx.com). Every example in this repo has been tested against the live API.

## Setup

1. Get an API key from [console.xbtfx.com](https://console.xbtfx.com)
2. Export it as an environment variable:

```bash
export XBTFX_API_KEY="xbtfx_live_your_key_here"
```

## Examples

| Language | Directory | Description |
|----------|-----------|-------------|
| [curl](curl/) | `curl/` | Every endpoint as a shell one-liner |
| [Python](python/) | `python/` | Full examples with error handling |
| [JavaScript](javascript/) | `javascript/` | Node.js examples using native fetch |
| [Go](go/) | `go/` | Idiomatic Go with gorilla/websocket |

## API Base URL

```
https://interface.xbtfx.com
```

## Quick Test

```bash
# Verify your key works
curl -s https://interface.xbtfx.com/v1/auth/status \
  -H "Authorization: Bearer $XBTFX_API_KEY"
```

## Documentation

- [API Documentation](https://console.xbtfx.com/docs)
- [XBTFX Skills Hub](https://github.com/XBTFX/xbtfx-skills-hub) — AI agent skill files

## License

MIT
