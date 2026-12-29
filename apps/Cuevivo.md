---
layout: app

permalink: /Cuevivo/
description: "Show control for theatre and live events: audio, video, lights and mixers"
license: "GPL-3.0-only"

icons:
  - Cuevivo/icons/256x256/cuevivo.png
screenshots:
- https://raw.githubusercontent.com/fantoma/cuevivo/main/docs/screenshots/main.png

authors:
  - name: "fantoma"
    url: "https://github.com/fantoma"

links:
  - type: GitHub
    url: fantoma/cuevivo
  - type: Download
    url: https://github.com/fantoma/cuevivo/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Cuevivo
    GenericName: Show control
    Comment: Cue audio, video, luci e mixer per lo spettacolo
    Exec: cuevivo %f
    Icon: cuevivo
    Terminal: false
    StartupNotify: true
    StartupWMClass: Cuevivo
    Categories: AudioVideo
    MimeType: application/x-cuestage
    Keywords: cue
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|fantoma|cuevivo|latest|Cuevivo-*-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: GPL-3.0

appdata:
  Type: desktop-application
  ID: io.github.fantoma.cuevivo
  Name:
    C: Cuevivo
  Summary:
    C: 'Show control for theatre and live events: audio, video, lights and mixers'
  Description:
    C: >-
      <p>Cuevivo is a cue-based show-control system for theatre, concerts and events, along the lines of QLab.
            A show is a list of cues fired with GO: audio with fades, loops, effects and an output matrix; video and
            images on one or more screens with crops, masks and presets; text and subtitles; clocks and countdowns;
            lights and mixer control over OSC and MIDI.</p>
      <ul>
        <li>Audio engine with its own mixer, effect racks and buses, ducking and loudness normalisation</li>
        <li>GPU video output with layers, fades, crops, vector masks and live inputs (cameras, RTSP streams)</li>
        <li>PANEL and GRID views, keyboard, presenter and MIDI controllers, web remote for phones and tablets</li>
        <li>Master, redundancy and remote instances over the network</li>
        <li>OSC (also plain-text UDP like QLab) and MIDI out to consoles, lighting desks and video switchers</li>
      </ul>
  
      <p>Cuevivo is experimental software: do not use it in production. It is available in Italian, English and
            Slovenian.</p>
  ProjectLicense: GPL-3.0-only
  Categories:
  - AudioVideo
  - Audio
  - Video
  Keywords:
    C:
    - cue
    - show control
    - theatre
    - QLab
  Url:
    homepage: https://github.com/fantoma/cuevivo
    bugtracker: https://github.com/fantoma/cuevivo/issues
  Launchable:
    desktop-id:
    - io.github.fantoma.cuevivo.desktop
  Screenshots:
  - default: true
    caption:
      C: 'The main window: cue list, active cues, video preview and the inspector'
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/fantoma/cuevivo/main/docs/screenshots/main.png
      lang: C
  Releases:
  - version: 1.0.63
    unix-timestamp: 1797984000
  ContentRating:
    oars-1.1: {}
---
