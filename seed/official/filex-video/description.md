# Video player

Plays videos in filex, **including the ones the browser cannot play**: a
camera's 4:2:2 10-bit HEVC or H.264 (Sony XAVC, Canon, Panasonic), ProRes,
MXF, AVCHD (`.mts`, `.m2ts`), AVI, WMV, MPEG-2 and more.

- **The file as it is first:** a file the browser plays is streamed as it
  is, with no load on the server and seeking anywhere at once. The player
  tries it and watches whether pictures arrive; when the browser fails, it
  switches to a conversion by itself and says why under the picture.
- **Converted on the server while you watch**, by filex's own ffmpeg, to
  H.264 and AAC at 1080p, 720p or 480p, on the **graphics card** when filex
  finds one that works (Intel Quick Sync, VA-API on Intel or AMD, NVIDIA
  NVENC) and on the processor otherwise. Nothing is stored: no copy, no
  converted file, no cache.
- **HDR footage is tone-mapped to SDR** (PQ and HLG), on the graphics where
  it can, on the processor otherwise.
- **Its own controls:** a timeline that shows what the browser holds,
  volume, a quality switch (Original, 1080p, 720p, 480p), the file's details
  (container, codecs, chroma and bit depth, frame rate, sound, and how it
  plays) and full screen, with keys.
- **It says what happens:** the server busy with as many conversions as it
  allows, a server slower than the video, a conversion that ran out of
  memory, a browser that plays no conversion (Safari).
- **On share links**, where an administrator turns it on: the same player
  for a visitor nobody signed in, within the link's own rules.

23 kinds of video: `.mp4`, `.m4v`, `.mov`, `.qt`, `.3gp`, `.3g2`, `.f4v`,
`.webm`, `.mkv`, `.ogv`, `.mxf`, `.mts`, `.m2ts`, `.m2t`, `.avi`, `.wmv`,
`.asf`, `.flv`, `.mpg`, `.mpeg`, `.m2v`, `.vob`, `.dv`.

The app reads the video you open and nothing else. It writes nothing,
keeps nothing and has no network. Conversions use the server's processor
or graphics card within filex's limits (by default 2 at a time, 1 per
person).

Needs filex 0.63 or later; conversions need ffmpeg (filex's full image).
English and Turkish.

The pictures show the Sintel trailer, © Blender Foundation,
[durian.blender.org](https://durian.blender.org), under
[CC BY 3.0](https://creativecommons.org/licenses/by/3.0/).

Source and issues:
[github.com/BRF-Tech/filex-video](https://github.com/BRF-Tech/filex-video).
