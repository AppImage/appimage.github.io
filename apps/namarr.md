---
layout: app

permalink: /namarr/
description: "Renamer for movies, series, anime and music, a free FileBot and ReNamer alternative"
license: "AGPL-3.0-only"

icons:
  - namarr/icons/scalable/namarr.svg
screenshots:
- https://raw.githubusercontent.com/firsttris/namarr/main/docs/screenshot-workbench.png

authors:
  - name: "firsttris"
    url: "https://github.com/firsttris"

links:
  - type: GitHub
    url: firsttris/namarr
  - type: Download
    url: https://github.com/firsttris/namarr/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: namarr
    GenericName: Media Renamer
    GenericName[de]: Medien-Umbenenner
    Comment: Rename movies, series, anime and music with a preview and undo
    Comment[de]: Filme, Serien, Anime und Musik umbenennen, mit Vorschau und Rückgängig
    Exec: namarr
    Icon: namarr
    Terminal: false
    Categories: AudioVideo
    Keywords: renamer
    Keywords[de]: Umbenennen
    StartupWMClass: namarr
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|firsttris|namarr|latest|namarr-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.17
    X-AppImage-Payload-License: AGPL-3.0

appdata:
  Type: desktop-application
  ID: io.github.firsttris.namarr
  Name:
    C: namarr
  Summary:
    C: Renamer for movies, series, anime and music, a free FileBot and ReNamer alternative
  Description:
    C: >-
      <p>namarr gives your media files the names Plex, Jellyfin, Emby and Kodi expect. It looks every movie, episode and
            album up in a real metadata database (TMDB, TheTVDB, TVmaze, AniDB or MusicBrainz), shows the new name next to
            the old one before anything happens, and moves the file into your library. For everything else, photos, scans
            or documents, it renames with rules like ReNamer: replace, regular expressions, numbering, EXIF dates and more.</p>
      <ul>
        <li>Preview first: every job starts in test mode and only shows old and new names, with the match and its confidence</li>
        <li>Undo, always: per file, per job or back to a point in time, as long as the target is unchanged</li>
        <li>Naming formats for Plex, Jellyfin, Emby and Kodi built in, your own templates, or the format detected from your
      existing library</li>
        <li>Anime with AniDB and absolute numbering, aired and DVD order for series, IDs in folder names</li>
        <li>Music albums matched against MusicBrainz by tags, track count and track lengths</li>
        <li>Conflicts handled: skip, overwrite with a backup, add a suffix, or keep the better file by resolution, HDR, codec
      and audio</li>
        <li>Watch folders that rename finished downloads, with an inbox for matches that need your approval</li>
        <li>Reads resolution, codecs and tags with ffprobe, which comes with the AppImage</li>
      </ul>
  
      <p>The AppImage runs namarr on your own computer, in its own window, with its data in your home folder. It listens
            only on this computer and needs no login. On a home server or NAS, namarr runs as a Docker container instead.
            The interface is in English and German. Free and open source under the AGPL.</p>
  ProjectLicense: AGPL-3.0-only
  Categories:
  - AudioVideo
  - Utility
  Keywords:
    C:
    - renamer
    - rename
    - batch rename
    - media
    - movies
    - series
    - TV shows
    - anime
    - music
    - TMDB
    - TheTVDB
    - TVmaze
    - AniDB
    - MusicBrainz
    - Plex
    - Jellyfin
    - Emby
    - Kodi
    - FileBot alternative
    - ReNamer alternative
    - media library
  Url:
    homepage: https://github.com/firsttris/namarr
    bugtracker: https://github.com/firsttris/namarr/issues
    help: https://firsttris.github.io/namarr/
  Launchable:
    desktop-id:
    - io.github.firsttris.namarr.desktop
  Provides:
    binaries:
    - namarr
  Screenshots:
  - default: true
    caption:
      C: 'The workbench: a season with old and new names and the template editor'
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/firsttris/namarr/main/docs/screenshot-workbench.png
      lang: C
  - caption:
      C: The dashboard with the inbox, watch folders and the latest jobs
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/firsttris/namarr/main/docs/screenshot-dashboard.png
      lang: C
  - caption:
      C: 'The inbox: uncertain matches wait for your approval or a correction'
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/firsttris/namarr/main/docs/screenshot-inbox.png
      lang: C
  - caption:
      C: 'The history: every rename can be undone per file, per job or back to a point in time'
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/firsttris/namarr/main/docs/screenshot-history.png
      lang: C
  Releases:
  - version: 0.2.1
    unix-timestamp: 1797552000
  ContentRating:
    oars-1.1: {}
---
