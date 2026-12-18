---
layout: app

permalink: /MosaicSaver/
description: "Infinite photo-mosaic zoom screen saver"
license: "LicenseRef-proprietary=https://polyformproject.org/licenses/noncommercial/1.0.0/"

icons:
  - MosaicSaver/icons/256x256/mosaicsaver.png
screenshots:
- https://raw.githubusercontent.com/TerreFroide/mosaicsaver/main/docs/screenshot-1.jpg

authors:
  - name: "TerreFroide"
    url: "https://github.com/TerreFroide"

links:
  - type: GitHub
    url: TerreFroide/mosaicsaver
  - type: Download
    url: https://github.com/TerreFroide/mosaicsaver/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Mosaic Saver
    Comment: Photo mosaic screen saver
    Comment[fr]: Économiseur d'écran photomosaïque
    Exec: MosaicSaver config
    Icon: mosaicsaver
    Categories: Settings
    Terminal: false
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.35

appdata:
  Type: desktop-application
  ID: io.github.terrefroide.mosaicsaver
  Name:
    C: Mosaic Saver
  Summary:
    fr: 'Économiseur d''écran : zoom infini en photomosaïque'
    C: Infinite photo-mosaic zoom screen saver
  Description:
    fr: >-
      <p>Mosaic Saver affiche une de vos photos puis zoome dedans sans fin. La photo se pixelise
            et chaque « pixel » devient une autre de vos photos de couleur proche. L&apos;une d&apos;elles
            remplit l&apos;écran à la fin du zoom, et le voyage continue.</p>
    C: >-
      <p>Mosaic Saver shows one of your photos, then zooms into it endlessly. The photo becomes
            pixelated and each &quot;pixel&quot; turns into another of your photos with a matching color.
            One of them fills the screen at the end of the zoom, and the journey goes on.</p>
      <p>A getting-started assistant asks for your photo folder; the screen saver then starts
            by itself when the computer is idle (Wayland, GNOME and X11, nothing else to install).
            Interface in 10 languages, multi-monitor support, low CPU and GPU load.</p>
      <p>Free for non-commercial use and for charitable organizations (PolyForm Noncommercial 1.0.0).</p>
  ProjectLicense: LicenseRef-proprietary=https://polyformproject.org/licenses/noncommercial/1.0.0/
  Categories:
  - Settings
  - Graphics
  Keywords:
    C:
    - screensaver
    - screen saver
    - photo mosaic
    - zoom
  Url:
    homepage: https://github.com/TerreFroide/mosaicsaver
    bugtracker: https://github.com/TerreFroide/mosaicsaver/issues
  Launchable:
    desktop-id:
    - io.github.terrefroide.mosaicsaver.desktop
  Screenshots:
  - default: true
    caption:
      fr: Une photo recomposée avec des centaines d'autres photos
      C: A photo rebuilt from hundreds of other photos
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/TerreFroide/mosaicsaver/main/docs/screenshot-1.jpg
      lang: C
  - caption:
      fr: 'Plus près : chaque case est une photo de couleur proche'
      C: 'Closer: each cell is a photo with a matching color'
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/TerreFroide/mosaicsaver/main/docs/screenshot-2.jpg
      lang: C
  - caption:
      fr: La fenêtre de configuration
      C: The settings window
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/TerreFroide/mosaicsaver/main/docs/screenshot-3.png
      lang: C
  Releases:
  - version: 0.2.1
    unix-timestamp: 1795996800
  - version: 0.2.0
    unix-timestamp: 1795996800
  - version: 0.1.2
    unix-timestamp: 1795996800
  - version: 0.1.1
    unix-timestamp: 1795910400
  - version: 0.1.0
    unix-timestamp: 1795910400
  ContentRating:
    oars-1.1: {}
---
