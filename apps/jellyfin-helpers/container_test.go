package main

import (
	"testing"

	helpers "github.com/npawelek/containers/tests"
)

func Test(t *testing.T) {
	image := helpers.GetTestImage("ghcr.io/npawelek/jellyfin-helpers:rolling")

	helpers.RequireCommandSucceeds(t, image, nil, "sh", "-c",
		`out="$(yt-dlp -v 2>&1)"; echo "$out"; `+
			`echo "$out" | grep -q "JS runtimes: deno-" && `+
			`echo "$out" | grep -q "yt_dlp_ejs-" && `+
			`echo "$out" | grep -q "exe versions: ffmpeg .*ffprobe"`)

	helpers.RequireCommandSucceeds(t, image, nil, "deno", "eval", "console.log(1 + 1)")

	helpers.RequireCommandSucceeds(t, image, nil, "sh", "-c",
		`set -e; cd /tmp; `+
			`ffmpeg -v error -f lavfi -i testsrc=d=1:s=64x64 -f lavfi -i sine=d=1 -c:v mpeg4 -c:a aac -metadata title=youtube in.mp4; `+
			`ffmpeg -v error -i in.mp4 -map 0 -c copy -map_metadata -1 -metadata YOUTUBE_ID=dQw4w9WgXcQ -f matroska out.tmp; `+
			`tags="$(ffprobe -v error -show_entries format_tags -of default=nw=1 out.tmp)"; echo "$tags"; `+
			`echo "$tags" | grep -qx "TAG:YOUTUBE_ID=dQw4w9WgXcQ"; `+
			`! echo "$tags" | grep -qi "TAG:title="`)

	helpers.RequireCommandSucceeds(t, image, nil, "python3", "-c",
		`import sqlite3, ssl, zoneinfo; zoneinfo.ZoneInfo("America/Chicago"); ssl.create_default_context()`)
}
