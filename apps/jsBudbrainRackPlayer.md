---
layout: app

permalink: /jsBudbrainRackPlayer/
description: "A music player that looks and sounds like a classic hi-fi rack"
license: "LicenseRef-proprietaryLicenseRef-proprietary"

icons:
  - jsBudbrainRackPlayer/icons/128x128/jsbudbrainrackplayer.png
screenshots:
- https://www.budbrain.de/budbrain-software/images/linux/jsbudbrainrackplayer_01-rack-dark.png

authors:

links:
  - type: Download
    url: https://www.budbrain.de/appimage/jsbudbrainrackplayer-x86_64.AppImage

desktop:
  Desktop Entry:
    Type: Application
    Name: jsBudbrainRackPlayer
    GenericName: Music Player
    GenericName[de]: Musikspieler
    Comment: A music player that looks and sounds like a classic hi-fi rack
    Comment[de]: Ein Musikspieler wie eine klassische Stereoanlage
    Exec: jsBudbrainRackPlayer %F
    Icon: jsbudbrainrackplayer
    Terminal: false
    Categories: AudioVideo
    MimeType: audio/mpeg
    Keywords: music
    StartupWMClass: jsbudbrainrackplayer
    X-AppImage-Version: 1.0.0
  AppImageHub:
    X-AppImage-UpdateInformation: zsync|https://www.budbrain.de/appimage/jsbudbrainrackplayer-x86_64.AppImage.zsync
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
  ID: de.budbrain.jsBudbrainRackPlayer
  Name:
    C: jsBudbrainRackPlayer
  Summary:
    C: A music player that looks and sounds like a classic hi-fi rack
    de: Ein Musikspieler wie eine klassische Stereoanlage
  Description:
    C: >-
      <p>Remember the hi-fi tower in the living room? Here it is again, for your own music: glowing display, dancing needles,
      walnut sides and a rack you fill just the way you like it.</p>
  
      <p>Pick a folder and press play. One track flows into the next like at a good party, and quiet songs no longer make you
      reach for the volume.</p>
  
      <p>Add an equalizer, sound effects, warm tube sound or a visualizer that moves to the beat. Or leave the rack empty and
      keep a beautiful, simple player.</p>
  
      <ul>
        <li>Plays your MP3, FLAC and WAV music</li>
        <li>Mixes from track to track like a DJ</li>
        <li>Every song equally loud, without spoiling the music</li>
        <li>More bass, more space or a warm vintage sound</li>
        <li>Visuals that dance to your music, full screen too</li>
        <li>Small mini player for the edge of your screen</li>
        <li>Available in 83 languages</li>
      </ul>
  ProjectLicense: LicenseRef-proprietary
  Categories:
  - AudioVideo
  - Audio
  - Player
  Url:
    homepage: https://www.budbrain.de
  Launchable:
    desktop-id:
    - jsbudbrainrackplayer.desktop
  Provides:
    binaries:
    - jsBudbrainRackPlayer
  Screenshots:
  - default: true
    caption:
      C: The rack with player, visualizer and equalizer
      de: Das Rack mit Player, Visualizer und Equalizer
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/jsbudbrainrackplayer_01-rack-dark.png
      lang: C
  - caption:
      C: Just the player, your folders and your playlist
      de: Nur der Player, die Ordner und die Playlist
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/jsbudbrainrackplayer_02-player-silver.png
      lang: C
  - caption:
      C: Visuals that dance to your music, full screen
      de: Bilder, die zur Musik tanzen, im Vollbild
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/jsbudbrainrackplayer_03-visualizer-dark.png
      lang: C
  - caption:
      C: The whole hi-fi side by side, in silver
      de: Die ganze Anlage nebeneinander, in Silber
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/jsbudbrainrackplayer_04-all-units-silver.png
      lang: C
  - caption:
      C: The small mini player
      de: Der kleine Mini-Player
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/jsbudbrainrackplayer_05-mini-dark.png
      lang: C
  Releases:
  - version: 1.0.0
    unix-timestamp: 1798329600
    description:
      C: >-
        <p>First release.</p>
  ContentRating:
    oars-1.1: {}
---
