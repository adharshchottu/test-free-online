# Test Free Online Tools

A collection of free online tools for testing, development, and productivity.

## 🎨 Design & Poster Tools

### Typinks Poster Generator
Create customizable social media posters for observance days with text, date, and background customization. [Try it online](https://tools.typinks.com/typinks-poster-generator/)

**Features:** Customizable text/date, font controls, Unsplash integration, PNG download

### Kroenger Poster Generator  
Environmental awareness poster creator with custom backgrounds and text styling. [Try it online](https://tools.typinks.com/kroenger-poster-generator/)

**Features:** Custom backgrounds, text styling, font/layout adjustment, PNG export

### PNG Compressor
Make PNG images smaller without uploading them. [Try it online](https://tools.typinks.com/png-compressor/)

**Features:** Written in Go and run in the browser with WebAssembly, several images at once, 32 to 256 colours or lossless, dithering, before/after comparison, keeps transparency and colour profiles

### GIF Maker
Turn a video clip or photos into an animated GIF without uploading them. [Try it online](https://tools.typinks.com/gif-maker/)

**Features:** Clips of up to 15 seconds from any video the browser can play, up to 100 photos, size, frame rate and quality settings, only stores what changes between frames, no watermark

The PNG Compressor and GIF Maker share one Go program. Its compiled `src/lib/png/compressor.wasm` is committed, so building the site doesn't need Go. After changing the code in `png-compressor-wasm/`, run `go test ./...` there and then `pnpm build:wasm`.

## 🔧 Developer Tools

### Server Side Events (SSE) Tester
Test SSE endpoints with real-time message viewing and story mode. [Try it online](https://tools.typinks.com/sse/)

**Features:** Real-time messaging, story mode, connection status, error handling

### Redis Lua Script Executor
Execute and test Lua scripts with Redis using Monaco Editor. [Try it online](https://tools.typinks.com/redis-lua/)

**Features:** Syntax highlighting, argument support, execution results, error debugging

### JSON Formatter & Validator
Format, minify and validate JSON with exact error locations. [Try it online](https://tools.typinks.com/json-formatter/)

**Features:** Live validation, line/column errors, 2/4 space or tab indent, minify, sort keys, copy and download

### Base64 & URL Encoder
Encode and decode Base64, Base64URL and URL (percent) encoding. [Try it online](https://tools.typinks.com/base64-url-encoder/)

**Features:** Unicode-safe Base64 and Base64URL, URL component and full address modes, forgiving decoding, file to data URL, swap and copy

### JWT Decoder
Decode JSON Web Tokens and verify their signatures without the token leaving your browser. [Try it online](https://tools.typinks.com/jwt-decoder/)

**Features:** Colour-coded token parts, readable exp/iat/nbf dates, expiry status, HS256/384/512 secret and RS/PS/ES PEM public key verification

### Regex Tester
Test JavaScript regular expressions with live match highlighting. [Try it online](https://tools.typinks.com/regex-tester/)

**Features:** Live highlighting, numbered and named groups, replace preview, all JS flags, runaway pattern protection, quick reference

### Cron Expression Explainer
Read cron expressions in plain English and see the next run times. [Try it online](https://tools.typinks.com/cron-explainer/)

**Features:** Plain-English summary, field-by-field breakdown, next 5/10/20 runs in local time or UTC, names, steps, ranges, @daily macros, shareable links

### UUID & Hash Generator
Generate UUIDs and MD5/SHA hashes of text or files. [Try it online](https://tools.typinks.com/uuid-hash-generator/)

**Features:** UUID v4 and v7 in bulk, uppercase/no-hyphen/brace formats, UUID inspector with creation time, MD5, SHA-1, SHA-256, SHA-384, SHA-512, HMAC, file hashing, hex or Base64

### MP3 Tag Editor
Edit MP3 metadata and cover art without uploading the file. [Try it online](https://tools.typinks.com/mp3-tag-editor/)

**Features:** Title, artist, album, album artist, composer, genre, year, track, disc, comment, lyrics and cover art, reads ID3v1 and ID3v2.2/2.3/2.4, keeps tags it doesn't show, no re-encoding

### Unix Timestamp Converter
Convert Unix timestamps to dates and back, across time zones. [Try it online](https://tools.typinks.com/timestamp-converter/)

**Features:** Live epoch clock, auto-detects seconds/ms/µs/ns, ISO 8601, RFC 2822, relative time, ISO week, date to timestamp in any IANA zone with DST handling, custom time zone list

## 📝 Productivity Tools

### Text Editor
Lightweight online text editor that saves as you type. [Try it online](https://tools.typinks.com/text-editor/)

**Features:** Word, character and line counts, Markdown-style bold/italic/underline shortcuts, copy, .txt download, auto-save

### Pomodoro Planner
25/5 focus timer with a kanban task board. [Try it online](https://tools.typinks.com/planner/)

**Features:** Pomodoro timer, To-Do / Doing / Done columns, saved in the browser

## 📊 Calculator Tools

### Prelims Marks Calculator
Calculate exam scores with negative marking support for competitive exams. [Try it online](https://tools.typinks.com/prelims-marks-calculator/)

**Features:** Negative marking options (1/2, 1/3, 1/4, 2/3), instant score calculation, percentage display

### Life Time Calculator
Calculate how long you've lived and share with friends. [Try it online](https://tools.typinks.com/life-time-calculator/)

**Features:** Real-time countdown, shareable links, days/hours/minutes/seconds display

## 🎮 Games & Puzzles

### Slide Puzzle
3x3 sliding puzzle game with custom image upload support. [Try it online](https://tools.typinks.com/slide-puzzle/)

**Features:** Custom image upload, move counter, completion celebration

### Sudoku
Classic 9x9 Sudoku game with validation and completion effects. [Try it online](https://tools.typinks.com/sudoku/)

**Features:** Interactive number input, validation, confetti on completion, mobile-friendly

## 💬 Community

### Chat Room
Public chat room with no signup. [Try it online](https://tools.typinks.com/chat/)

**Features:** Clickable links, name kept between visits

### Image Chat Room
Share images in a public room. [Try it online](https://tools.typinks.com/image-chat/)

**Features:** JPEG, PNG, GIF and WebP up to 15 MB

## 🛠️ Tech Stack

- **Frontend:** Astro, React, Vue, Svelte
- **Styling:** Tailwind CSS, Headless UI
- **Graphics:** react-konva, Canvas API
- **Backend:** Go (Redis/SSE servers), Next.js
- **Deployment:** Vercel
