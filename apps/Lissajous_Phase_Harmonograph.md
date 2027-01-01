---
layout: app

permalink: /Lissajous_Phase_Harmonograph/
description: "Coupled-pendulum phosphor harmonograph and microtonal harmonic synthesizer"
license: "CC-BY-NC-4.0"

icons:
  - Lissajous_Phase_Harmonograph/icons/64x64/io.github.mindluge.lissajous_harmonograph.png

screenshots:
  - Lissajous_Phase_Harmonograph/screenshot.png

authors:
  - name: "mindluge"
    url: "https://github.com/mindluge"

links:
  - type: GitHub
    url: mindluge/mindluge
  - type: Download
    url: https://github.com/mindluge/mindluge/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Lissajous Phase Harmonograph
    Comment: Coupled-pendulum phosphor harmonograph and microtonal harmonic synthesizer
    Exec: lissajous-harmonograph
    Icon: io.github.mindluge.lissajous_harmonograph
    Categories: AudioVideo
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|mindluge|mindluge|lissajous-harmonograph|Lissajous-Harmonograph-x86_64.AppImage.zsync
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
  ID: io.github.mindluge.lissajous_harmonograph
  Name:
    C: Lissajous Phase Harmonograph
  Summary:
    C: Coupled-pendulum phosphor harmonograph and microtonal harmonic synthesizer
  Description:
    C: >-
      <p>Lissajous Phase Harmonograph is a coupled-pendulum phosphor harmonograph visualizer and microtonal harmonic synthesizer
      featuring Just Intonation presets, fifths drone, and timestamped PNG mandala and stereo WAV audio export.</p>
  ProjectLicense: CC-BY-NC-4.0
  Url:
    homepage: https://mindluge.github.io/mindluge/
  Launchable:
    desktop-id:
    - io.github.mindluge.lissajous_harmonograph.desktop
  Provides:
    binaries:
    - lissajous-harmonograph
  ContentRating:
    oars-1.1: {}
---
