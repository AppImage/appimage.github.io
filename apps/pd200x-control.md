---
layout: app

permalink: /pd200x-control/
description: "Control the Maono PD200X and PD200XS microphone"
license: "GPL-3.0-only"

icons:
  - pd200x-control/icons/128x128/pd200x-control.png
screenshots:
- https://raw.githubusercontent.com/firsttris/pd200x-control/main/docs/screenshot-basics.png

authors:
  - name: "firsttris"
    url: "https://github.com/firsttris"

links:
  - type: GitHub
    url: firsttris/pd200x-control
  - type: Download
    url: https://github.com/firsttris/pd200x-control/releases

desktop:
  Desktop Entry:
    Categories: AudioVideo
    Comment: Control the Maono PD200X/PD200XS microphone (and PD100X, PD300X) on Linux
    Exec: pd200x-control
    StartupWMClass: pd200x-control
    Icon: pd200x-control
    Name: pd200x-control
    GenericName: Microphone settings
    Keywords: maono
    Terminal: false
    Type: Application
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
  ID: io.github.firsttris.pd200x-control
  Name:
    C: pd200x-control
  Summary:
    C: Control the Maono PD200X and PD200XS microphone
  Description:
    C: >-
      <p>pd200x-control sets everything MAONO Link sets on the Maono PD200X and PD200XS USB
            microphones, on Linux: gain, mute, headphone monitoring, noise cancellation, the EQ profiles,
            a 7-band parametric EQ, compressor, limiter and the RGB ring light. The PD100X and PD300X
            speak the same protocol and work experimentally.</p>
      <ul>
        <li>A live level meter that shows where your voice peaks</li>
        <li>The system microphone volume up to 200 % for quiet dynamic microphones</li>
        <li>Find my level: gain and volume from five seconds of speech</li>
        <li>A test recording through PipeWire, to hear yourself as others hear you</li>
      </ul>
  
      <p>The microphone needs a udev rule on the host once, so your user may open it; the app shows
            the commands.</p>
  ProjectLicense: GPL-3.0-only
  Categories:
  - AudioVideo
  - Audio
  Keywords:
    C:
    - Maono
    - PD200X
    - PD200XS
    - microphone
    - USB microphone
    - gain
    - equalizer
    - noise cancellation
    - RGB
    - PipeWire
    - MAONO Link
  Url:
    homepage: https://github.com/firsttris/pd200x-control
    bugtracker: https://github.com/firsttris/pd200x-control/issues
    help: https://firsttris.github.io/pd200x-control/
  Launchable:
    desktop-id:
    - pd200x-control.desktop
  Provides:
    modaliases:
    - usb:v352Fp0104d*
    binaries:
    - pd200x
  Screenshots:
  - default: true
    caption:
      C: Live level, gain, system microphone volume and monitoring
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/firsttris/pd200x-control/main/docs/screenshot-basics.png
      lang: C
  - caption:
      C: EQ profiles and the 7-band parametric EQ
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/firsttris/pd200x-control/main/docs/screenshot-sound.png
      lang: C
  - caption:
      C: The RGB ring light
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/firsttris/pd200x-control/main/docs/screenshot-light.png
      lang: C
  - caption:
      C: Find my level
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/firsttris/pd200x-control/main/docs/screenshot-calibrate.png
      lang: C
  Releases:
  - version: 0.1.16
    unix-timestamp: 1797552000
  ContentRating:
    oars-1.1: {}
---
