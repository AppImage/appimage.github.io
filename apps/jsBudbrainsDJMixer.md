---
layout: app

permalink: /jsBudbrainsDJMixer/
description: "Two decks, a mixer and beat sync for your own music"
license: "LicenseRef-proprietaryLicenseRef-proprietary"

icons:
  - jsBudbrainsDJMixer/icons/128x128/jsbudbrainsdjmixer.png
screenshots:
- https://www.budbrain.de/budbrain-software/images/linux/jsbudbrainsdjmixer_01-dark-mixing.png

authors:

links:
  - type: Download
    url: https://www.budbrain.de/appimage/jsbudbrainsdjmixer-x86_64.AppImage

desktop:
  Desktop Entry:
    Type: Application
    Name: jsBudbrainsDJMixer
    GenericName: DJ Mixer
    GenericName[de]: DJ-Mischpult
    Comment: Two decks, a mixer and beat sync for your own music
    Comment[de]: Zwei Decks, ein Mischpult und Beat-Sync für deine eigene Musik
    Exec: jsBudbrainsDJMixer %F
    Icon: jsbudbrainsdjmixer
    Terminal: false
    Categories: AudioVideo
    MimeType: audio/mpeg
    Keywords: dj
    StartupWMClass: jsbudbrainsdjmixer
    X-AppImage-Version: 1.0.3
  AppImageHub:
    X-AppImage-UpdateInformation: zsync|https://www.budbrain.de/appimage/jsbudbrainsdjmixer-x86_64.AppImage.zsync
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

appdata:
  Type: desktop-application
  ID: de.budbrain.jsBudbrainsDJMixer
  Name:
    C: jsBudbrainsDJMixer
  Summary:
    C: Two decks, a mixer and beat sync for your own music
  Description:
    C: >-
      <p>A DJ mixer for your own music: two turntables, a mixer in the middle and the crossfader at the bottom. Pick your tracks
      in the browser next to each deck, watch the waveform scroll by and mix one track into the next.</p>
  
      <p>The tempo of every track is found automatically, and Sync brings both decks to the same tempo and beat.</p>
  
      <p>Preview the next track in your headphones while the dance floor hears the main output. Demo songs by Budbrain are included,
      so you can start mixing right away.</p>
  
      <ul>
        <li>Two decks with turntables, pitch and a zoomable waveform</li>
        <li>Automatic tempo detection and beat sync</li>
        <li>Highs, mids and lows with kill, filter and balance per channel</li>
        <li>Headphone preview on its own output, or one ear each</li>
        <li>Eight loop pads per track and one-shot sounds</li>
        <li>Auto gain brings the next track to the same loudness</li>
        <li>Browser with length, tempo and star ratings</li>
        <li>Your last session comes back on the next start</li>
        <li>Available in 83 languages</li>
      </ul>
  ProjectLicense: LicenseRef-proprietary
  Categories:
  - AudioVideo
  - Audio
  - Mixer
  Url:
    homepage: https://www.budbrain.de
  Launchable:
    desktop-id:
    - jsbudbrainsdjmixer.desktop
  Provides:
    binaries:
    - jsBudbrainsDJMixer
  Screenshots:
  - default: true
    caption:
      C: Two decks in the mix, beat sync on
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/jsbudbrainsdjmixer_01-dark-mixing.png
      lang: C
  - caption:
      C: Editing a loop in the light design
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/jsbudbrainsdjmixer_02-light-loop.png
      lang: C
  - caption:
      C: Zoomed waveform and headphone preview
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/jsbudbrainsdjmixer_03-dark-zoom.png
      lang: C
  - caption:
      C: Browser sorted by tempo and rating
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/jsbudbrainsdjmixer_04-light-browser.png
      lang: C
  - caption:
      C: A track close to its end
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/jsbudbrainsdjmixer_05-dark-end-warning.png
      lang: C
  Releases:
  - version: 1.0.3
    unix-timestamp: 1797033600
    description:
      C: >-
        <ul>
          <li>A playing deck no longer follows a stopped deck</li>
          <li>Small improvements and bug fixes</li>
        </ul>
  - version: 1.0.2
    unix-timestamp: 1797033600
    description:
      C: >-
        <ul>
          <li>More precise beat sync between different tracks</li>
          <li>New system check shows what to install for sound</li>
          <li>Small improvements and bug fixes</li>
        </ul>
  - version: 1.0.1
    unix-timestamp: 1797033600
    description:
      C: >-
        <ul>
          <li>Edit loops in a still waveform with the new lock button</li>
          <li>Split headphones with its own volume fader</li>
          <li>Small improvements and bug fixes</li>
        </ul>
  - version: 1.0.0
    unix-timestamp: 1797033600
    description:
      C: >-
        <p>First release.</p>
  ContentRating:
    oars-1.1: {}
---
