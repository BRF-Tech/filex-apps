# Folder colors

A color and an icon for any folder, set from its right-click menu: select one
folder or several, **Folder color…**, and choose.

- **A color** from a palette of fourteen, or any HEX value.
- **An icon** on the folder: one of filex's sixteen (star, heart, check mark,
  flag, bookmark, lightning, cloud, home, briefcase, person, people,
  calendar, music, photos, videos, code), or **an SVG of your own**.
- **Just for me** or **for everyone**. Your own look is seen only by you and
  drawn over the team's; anybody who can see a folder may give it one. The
  team's look is seen by everybody who sees the folder and needs edit
  permission on it, which filex checks at every write.
- **Back to default** drops the look you chose and leaves the other one as
  it is.

filex keeps the look and draws it the same way in every view: the list, the
grid and the gallery, with folder previews on or off, the folder peek, the
details panel and the command palette, in the web app, the desktop app and
every embed, light and dark. Nothing is written to the folder or the
storage, so a read-only storage takes a look too, and the look stays with the
folder when it is renamed or moved inside its storage.

**Your own SVG** is checked by filex's own gate before anything is queued:
shapes and paths only, no script, style, link, image or font, at most 16 KiB.
A file that does not pass is refused whole, never cleaned, and the dialog says
why. filex serves the icon as an inert picture and paints it in one color,
like its own icons. The picture is kept once, by its content address: anybody
signed in to the same filex tenant who has that address can open it.

The app asks for one permission, `folders:look`. It reads and writes no file,
keeps no data of its own and has no network.

Needs filex 0.66 or later. English and Turkish.

Source and issues:
[github.com/BRF-Tech/filex-folder-colors](https://github.com/BRF-Tech/filex-folder-colors).
