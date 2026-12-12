---
layout: app

permalink: /Ausha/
description: "Stream desktop audio to receivers on the local network"
license: "GPL-3.0-or-later"

icons:
  - Ausha/icons/512x512/io.github.aaxis_em.ausha.png

screenshots:
  - Ausha/screenshot.png

authors:
  - name: "aaxis-em"
    url: "https://github.com/aaxis-em"

links:
  - type: GitHub
    url: aaxis-em/ausha
  - type: Download
    url: https://github.com/aaxis-em/ausha/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Ausha
    GenericName: Desktop audio streaming
    Comment: Stream desktop audio to receivers on the local network
    Exec: ausha
    Icon: io.github.aaxis_em.ausha
    Categories: AudioVideo
    Terminal: true
    Keywords: audio
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: none
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true
    X-AppImage-Payload-License: GPL-3.0

appdata:
  Type: desktop-application
  ID: io.github.aaxis_em.ausha
  Name:
    C: Ausha
  Summary:
    C: Stream desktop audio to receivers on the local network
  Description:
    C: >-
      <p>Ausha captures whatever this computer is already playing and streams it as
            Opus audio in RTP to receivers on the same network: the Ausha Android app,
            or ausha-recv on another computer.</p>
      <p>Call mode runs the traffic the other way as well, publishing a receiver&apos;s
            microphone here as a capture device named ausha, so a call taken on this
            machine can be spoken into from a phone.</p>
      <p>Both programs are command line tools. They need ffmpeg and pactl on the
            host; this image bundles neither.</p>
  ProjectLicense: GPL-3.0-or-later
  Categories:
  - AudioVideo
  - Audio
  Url:
    homepage: https://aaxis-em.github.io/ausha/
    bugtracker: https://github.com/aaxis-em/ausha/issues
  Launchable:
    desktop-id:
    - io.github.aaxis_em.ausha.desktop
  Provides:
    binaries:
    - ausha
    - ausha-recv
  Releases:
  - version: 0.1.4
    unix-timestamp: 1797033600
    description:
      C: >-
        <p>The sender can add an output named Ausha (phone speaker) and stream only that, so chosen apps are heard on the phone
        and not on this computer.</p>
  - version: 0.1.3
    unix-timestamp: 1796947200
    description:
      C: >-
        <p>Android call mode turns the screen off while the phone is held to the ear.</p>
  - version: 0.1.2
    unix-timestamp: 1789948800
    description:
      C: >-
        <p>Build change only: the Android release build now runs R8.</p>
  - version: 0.1.0
    unix-timestamp: 1789862400
    description:
      C: >-
        <p>First release.</p>
  ContentRating:
    oars-1.1: {}
---
