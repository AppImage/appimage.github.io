---
layout: app

permalink: /Still/
description: "A quiet photo editor"
license: "GPL-3.0-or-later"

icons:
  - Still/icons/256x256/io.github.asbestboi.Still.png
screenshots:
- https://raw.githubusercontent.com/asbestboi/still/v0.7.3/assets/screenshots/presets.jpg

authors:
  - name: "asbestboi"
    url: "https://github.com/asbestboi"

links:
  - type: GitHub
    url: asbestboi/still
  - type: Download
    url: https://github.com/asbestboi/still/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Still
    GenericName: Photo Editor
    Comment: Edit tone, colour and film texture, and add restrained glitches
    Exec: still %f
    Icon: io.github.asbestboi.Still
    Terminal: false
    Categories: Graphics
    Keywords: photo
    MimeType: image/jpeg
    StartupWMClass: io.github.asbestboi.Still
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
    X-AppImage-Payload-License: GPL-3.0

appdata:
  Type: desktop-application
  ID: io.github.asbestboi.Still
  Name:
    C: Still
  Summary:
    C: A quiet photo editor
  Description:
    C: >-
      <p>Still edits the tone, colour and film texture of your photos, and adds a few restrained glitches.</p>
  
      <ul>
        <li>Opens JPEG, PNG, TIFF, WebP, GIF, EXR and camera RAW files</li>
        <li>Fifteen built-in presets with live thumbnails, and your own presets</li>
        <li>Exposure, contrast, white balance, split toning and noise reduction</li>
        <li>Masks: object selection, gradients, a brush and colour ranges</li>
        <li>Layers with text, blend modes, perspective and mesh</li>
        <li>Film grain, bloom, halation, vignette and other effects</li>
        <li>Glitches: pixel sort, data streaks, slice shift and RGB split</li>
        <li>A photo browser to mark photos and move the rest to the Trash</li>
      </ul>
  ProjectLicense: GPL-3.0-or-later
  Categories:
  - Graphics
  - Photography
  Keywords:
    C:
    - photo
    - raw
    - film
    - glitch
  Url:
    homepage: https://github.com/asbestboi/still
    bugtracker: https://github.com/asbestboi/still/issues
  Launchable:
    desktop-id:
    - io.github.asbestboi.Still.desktop
  Provides:
    binaries:
    - still
  Screenshots:
  - default: true
    caption:
      C: Presets on a photo of a misty valley
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/asbestboi/still/v0.7.3/assets/screenshots/presets.jpg
      lang: C
  - caption:
      C: Light and colour adjustments
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/asbestboi/still/v0.7.3/assets/screenshots/adjust.jpg
      lang: C
  - caption:
      C: A pixel sort glitch
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/asbestboi/still/v0.7.3/assets/screenshots/glitch.jpg
      lang: C
  - caption:
      C: The photo browser
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/asbestboi/still/v0.7.3/assets/screenshots/photos.jpg
      lang: C
  Releases:
  - version: 0.7.3
    unix-timestamp: 1796774400
    description:
      C: >-
        <p>Still is now under the GPL-3.0 license. Installs from Flatpak and Linux packages get their updates from the package
        manager.</p>
  - version: 0.7.1
    unix-timestamp: 1796774400
    description:
      C: >-
        <p>The AppImage now contains the keyboard and X11 libraries that Still needs, so it starts on more systems.</p>
  - version: 0.7.0
    unix-timestamp: 1795910400
    description:
      C: >-
        <p>Plugins for themes and preset packs, zoom and a histogram in the photo browser, layer crop and a faster clone brush.</p>
  - version: 0.6.0
    unix-timestamp: 1795651200
    description:
      C: >-
        <p>Noise reduction, Find a Control, an eye to hide each change, and separate adjustments, effects and glitches for each
        mask.</p>
  ContentRating:
    oars-1.1: {}
---
