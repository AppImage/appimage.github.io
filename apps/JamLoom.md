---
layout: app

permalink: /JamLoom/
description: "Practice with an editable bass, drums and guitar band"
license: "LicenseRef-ProprietaryLicenseRef-Proprietary"

icons:
  - JamLoom/icons/256x256/jamloom.png

screenshots:
  - JamLoom/screenshot.png

authors:
  - name: "hannes-wan"
    url: "https://github.com/hannes-wan"

links:
  - type: GitHub
    url: hannes-wan/jamloom-official
  - type: Download
    url: https://github.com/hannes-wan/jamloom-official/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: JamLoom
    Comment: Edit chord charts and practice with bass, drums and guitar
    Comment[zh_CN]: 编辑和弦乐谱，使用贝斯、鼓和吉他伴奏练习
    Exec: jamloom
    Icon: jamloom
    Categories: AudioVideo
    Keywords: Backing Band
    Keywords[zh_CN]: 伴奏
    StartupWMClass: com.hannessoftware.jamloom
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
  ID: com.hannessoftware.jamloom
  Name:
    C: JamLoom
  Summary:
    C: Practice with an editable bass, drums and guitar band
  Description:
    C: >-
      <p>JamLoom is a native accompaniment workbench for practicing chord progressions.
            Choose a progression from the library or edit your own chord chart, then
            play bass, drums and guitar with style-specific patterns and effects.</p>
      <ul>
        <li>Browse progressions by style and transpose them to your key</li>
        <li>Edit chords and sections, choose guitar strumming or arpeggios, and shape instrument tones</li>
        <li>Practice with playback, looping and per-instrument mixing; export MIDI, WAV and PDF</li>
        <li>Professional adds saving and opening portable JamLoom projects</li>
      </ul>
  ProjectLicense: LicenseRef-Proprietary
  Categories:
  - Audio
  - Music
  Url:
    homepage: https://hannes-software.com/
  Launchable:
    desktop-id:
    - com.hannessoftware.jamloom.desktop
  Provides:
    binaries:
    - jamloom
  Releases:
  - version: 0.1.8
    unix-timestamp: 1796083200
  - version: 0.1.7
    unix-timestamp: 1796083200
  - version: 0.1.6
    unix-timestamp: 1795996800
  - version: 0.1.5
    unix-timestamp: 1795996800
  - version: 0.1.4
    unix-timestamp: 1795824000
  - version: 0.1.3
    unix-timestamp: 1795737600
  - version: 0.1.2
    unix-timestamp: 1795478400
  - version: 0.1.1
    unix-timestamp: 1795305600
  - version: 0.1.0
    unix-timestamp: 1788393600
    description:
      C: >-
        <p>Native practice-band candidate with an editable chord chart, style-specific bass, drums and guitar, instrument effects,
        portable projects, and MIDI, WAV and PDF export.</p>
  ContentRating:
    oars-1.1: {}
---
