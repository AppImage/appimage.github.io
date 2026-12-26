---
layout: app

permalink: /Haul/
description: "Download manager for file hosters, a JDownloader and pyLoad alternative"
license: "AGPL-3.0-only"

icons:
  - Haul/icons/scalable/haul.svg
screenshots:
- https://raw.githubusercontent.com/firsttris/haul/main/docs/screenshot.png

authors:
  - name: "firsttris"
    url: "https://github.com/firsttris"

links:
  - type: GitHub
    url: firsttris/haul
  - type: Download
    url: https://github.com/firsttris/haul/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Haul
    GenericName: Download Manager
    GenericName[de]: Download-Manager
    Comment: 'Download manager for file hosters: downloads, extracts and sorts'
    Comment[de]: 'Download-Manager für Filehoster: lädt herunter, entpackt und sortiert'
    Exec: haul
    Icon: haul
    Terminal: false
    Categories: Network
    Keywords: download manager
    Keywords[de]: Download-Manager
    StartupWMClass: Haul
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|firsttris|haul|latest|haul-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.14
    X-AppImage-Payload-License: AGPL-3.0

appdata:
  Type: desktop-application
  ID: io.github.firsttris.haul
  Name:
    C: Haul
  Summary:
    C: Download manager for file hosters, a JDownloader and pyLoad alternative
  Description:
    C: >-
      <p>Haul downloads from file hosters such as Rapidgator, 1fichier, MEGA, ddownload or Gofile, extracts the archives
            and sorts the files into one folder per package. Paste the links or send them from the browser; Haul shows the
            progress live. Open source, one small program, and hoster plugins that an AI agent writes and repairs.</p>
      <ul>
        <li>Parallel queue, segmented downloads, resume after restarts, retries and a bandwidth limit</li>
        <li>Premium accounts and free downloads with waits; folder links resolved into their files; checksums verified</li>
        <li>Simple captchas solved by Haul, others in your own browser; Cloudflare&apos;s check with Byparr or FlareSolverr</li>
        <li>Link grabber with online check, package name, target folder and password before you start</li>
        <li>Click&apos;n&apos;Load and a browser extension for Chrome and Firefox with &quot;Send to Haul&quot;</li>
        <li>Videos from YouTube, Vimeo and the other sites yt-dlp supports, with SponsorBlock</li>
        <li>Extracts RAR, 7z and ZIP with a password list that learns; 7-Zip and unrar come with the AppImage</li>
        <li>Plugins in TypeScript that you can fix yourself, or let an agent write and repair</li>
      </ul>
  
      <p>The AppImage runs Haul on your own computer, in its own window, with the downloads in your Downloads folder.
            On a home server or NAS, Haul runs as a Docker container instead. In English, German and Simplified Chinese.</p>
  ProjectLicense: AGPL-3.0-only
  Categories:
  - Network
  - FileTransfer
  Keywords:
    C:
    - download manager
    - JDownloader
    - pyLoad
    - file hoster
    - Rapidgator
    - 1fichier
    - MEGA
    - ddownload
    - Gofile
    - Click'n'Load
    - premium
    - debrid
    - extract
    - RAR
    - yt-dlp
    - Download-Manager
    - Filehoster
  Url:
    homepage: https://github.com/firsttris/haul
    bugtracker: https://github.com/firsttris/haul/issues
    help: https://firsttris.github.io/haul/
  Launchable:
    desktop-id:
    - io.github.firsttris.haul.desktop
  Provides:
    binaries:
    - haul
  Screenshots:
  - default: true
    caption:
      C: The download queue with packages, running downloads and a bandwidth limit
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/firsttris/haul/main/docs/screenshot.png
      lang: C
  - caption:
      C: 'The link grabber: online check, package name and files before the download'
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/firsttris/haul/main/docs/screenshot-collector.png
      lang: C
  - caption:
      C: Finished downloads as they are on disk, with extract, move and delete
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/firsttris/haul/main/docs/screenshot-done.png
      lang: C
  - caption:
      C: Hoster accounts and plugins
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/firsttris/haul/main/docs/screenshot-accounts.png
      lang: C
  ContentRating:
    oars-1.1: {}
---
