---
layout: app

permalink: /ControlTogether/
description: "Play your games together, from anywhere"
license: "AGPL-3.0-only"

icons:
  - ControlTogether/icons/512x512/net.gamernova.controltogether.png
screenshots:
- https://raw.githubusercontent.com/Crypto90/ControlTogether/main/docs/images/screenshots/playing.jpg

authors:
  - name: "Crypto90"
    url: "https://github.com/Crypto90"

links:
  - type: GitHub
    url: Crypto90/ControlTogether
  - type: Download
    url: https://github.com/Crypto90/ControlTogether/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: ControlTogether
    Comment: 'Play your games together, from anywhere: on a PS5 or PS4, your computer
      or an Xbox'
    Exec: PSRemotePlayTogether
    Icon: net.gamernova.controltogether
    Categories: Game
    Keywords: Remote Play
    StartupWMClass: PSRemotePlayTogether
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|Crypto90|ControlTogether|latest|ControlTogether-*-linux-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.31
    X-AppImage-Payload-License: AGPL-3.0

appdata:
  Type: desktop-application
  ID: net.gamernova.controltogether
  Name:
    C: ControlTogether
  Summary:
    C: Play your games together, from anywhere
  Description:
    C: >-
      <p>Remember handing the controller to a friend on the couch? ControlTogether does that over the internet, and without
      anybody waiting for their turn.</p>
  
      <p>One of you shares a game: a PS5 or PS4 through Remote Play, a game on your Windows, Linux or Mac computer, your Xbox
      through the Xbox app, or a Steam Deck or gaming PC as a game computer. Friends join with an invite link, in the app (on
      a computer, a phone, a tablet or a TV) or straight in a web browser, see the same picture, hear the same sound and connect
      their own controller.</p>
  
      <ul>
        <li>A console sees all of you as one controller: play Together, One at a time, or Only me while friends watch, so any
      single-player game becomes something you play together</li>
        <li>A game on a computer or a game computer can make your friends players 2, 3 and 4, so a couch co-op game plays over
      the internet</li>
        <li>Voice chat, webcams, a text chat, friends and public rooms are built in</li>
        <li>Go live on Twitch straight from the app, or add the overlay to OBS, with every player, webcam and controller live
      and no capture card</li>
        <li>Friends who only want to join need no download: the invite opens in a web browser</li>
        <li>Make it yours: a controller colour, emotes and an entrance for everybody, free; and a new look every Friday with
      its stream scenes, controller skin, nameplate, emote pack and entrance, one piece at a time or all of them with a membership</li>
      </ul>
  
      <p>ControlTogether is free and open source, built on chiaki-ng. It is not endorsed or certified by Sony Interactive Entertainment,
      Microsoft or Valve.</p>
  DeveloperName:
    C: GamerNova.net
  ProjectLicense: AGPL-3.0-only
  Keywords:
    C:
    - Remote Play
    - PlayStation
    - PS5
    - PS4
    - Xbox
    - Steam Deck
    - co-op
    - multiplayer
    - voice chat
    - Twitch
    - OBS
  Url:
    homepage: https://controltogether.com/
    bugtracker: https://github.com/Crypto90/ControlTogether/issues
    help: https://github.com/Crypto90/ControlTogether#-faq
  Launchable:
    desktop-id:
    - net.gamernova.controltogether.desktop
  Provides:
    binaries:
    - PSRemotePlayTogether
  Screenshots:
  - default: true
    caption:
      C: Four players on one game picture, each controller in its own colour
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Crypto90/ControlTogether/main/docs/images/screenshots/playing.jpg
      width: 1600
      height: 1000
      lang: C
  - caption:
      C: 'A look''s whole set: controller skin, nameplate, emotes and entrance, a new one every Friday'
    thumbnails: []
    source-image:
      url: https://controltogether.com/img/store/look-set.jpg
      width: 1280
      height: 720
      lang: C
  - caption:
      C: 'The start page: host or join, and your consoles and game computers'
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Crypto90/ControlTogether/main/docs/images/screenshots/start-page.jpg
      width: 1600
      height: 1000
      lang: C
  - caption:
      C: 'The Host page: what to share, who gets in, and the invites'
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Crypto90/ControlTogether/main/docs/images/screenshots/host.jpg
      width: 1600
      height: 1000
      lang: C
  - caption:
      C: Public rooms, with a live picture of each game
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Crypto90/ControlTogether/main/docs/images/screenshots/public-rooms.jpg
      width: 1600
      height: 1000
      lang: C
  - caption:
      C: 'One at a time: taking turns, with the clock running'
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Crypto90/ControlTogether/main/docs/images/screenshots/who-plays.jpg
      width: 1600
      height: 1000
      lang: C
  - caption:
      C: 'The stream menu: the room, who controls, voice and webcams'
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Crypto90/ControlTogether/main/docs/images/screenshots/stream-menu.jpg
      width: 1600
      height: 1000
      lang: C
  - caption:
      C: 'Friends beside the game: who plays, who hosts, and Join'
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Crypto90/ControlTogether/main/docs/images/screenshots/friends.jpg
      width: 1600
      height: 1000
      lang: C
  - caption:
      C: 'The OBS overlay: every player, webcam and controller over the game'
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Crypto90/ControlTogether/main/docs/images/screenshots/obs-overlay.jpg
      width: 1600
      height: 900
      lang: C
  Releases:
  - version: 1.4.6
    unix-timestamp: 1797984000
    description:
      C: >-
        <ul>
          <li>The companion: your phone, a tablet or a second window as a live control panel beside the game, with scenes, chat,
        players, turns, clips and your own buttons, for hosts and friends. Scan a code, there is nothing to install</li>
          <li>Who gets in counts for private sessions too, a new invite stays the new one, and mouse and keyboard are only for
        the players you allow</li>
          <li>Leave me out of their streams counts in the OBS overlay as well, and pictures and names from others are checked
        before they are shown</li>
          <li>The start page keeps every button on the screen while a look is new</li>
        </ul>
  - version: 1.4.5
    unix-timestamp: 1797897600
    description:
      C: >-
        <ul>
          <li>One chat for Twitch and, with TikNova, TikTok: messages, gifts and follows, each with the sign of its platform,
        in a window of its own and on the stream</li>
          <li>Show a viewer&apos;s message big on the stream, hide one, or send them the viewer queue&apos;s link</li>
          <li>Messages read out loud in the computer&apos;s own voice, for you and, if you like, for your viewers</li>
        </ul>
  - version: 1.4.4
    unix-timestamp: 1797897600
    description:
      C: >-
        <ul>
          <li>Browser sources: any web page in your own stream, such as alerts, goals or a chat, on the wide picture, the upright
        one or both, with its sound, or only on your screen</li>
          <li>TikTok alerts, goals and chat with TikNova: its overlays are listed by themselves when it runs on your computer</li>
          <li>Alerts, stream scenes, browser sources and Twitch elements can be changed over the game while you are live</li>
        </ul>
  - version: 1.4.3
    unix-timestamp: 1797897600
    description:
      C: >-
        <ul>
          <li>Go live in several places at once: Twitch, YouTube, TikTok or any service with a stream URL and key, each with
        its own switch and state</li>
          <li>An upright picture of its own for phones, with your friends above the game, and every stream scene upright in
        every look</li>
          <li>Each kind of alert shows on the wide picture, the upright one or both, and is heard only there</li>
          <li>A preview window of what your viewers get, wide and upright</li>
        </ul>
  - version: 1.4.2
    unix-timestamp: 1797811200
    description:
      C: >-
        <ul>
          <li>A friend who streams can run your viewer queue for their stream: their app shows the queue and reads their Twitch
        chat, their stream gets its card, and your computer or console keeps letting the viewers in through your relay</li>
          <li>A QUEUE tag shows who runs the queue</li>
        </ul>
  - version: 1.4.1
    unix-timestamp: 1797811200
    description:
      C: >-
        <ul>
          <li>The viewer queue: a streamer&apos;s viewers get in line from the stream&apos;s link or QR code and play in turns,
        one or up to fifteen at a time, for a few minutes or a whole game round</li>
          <li>!join and a code in Twitch chat proves a viewer&apos;s name; subscribers, VIPs and moderators can go first</li>
          <li>Microphone, webcam and chat for everybody from the queue or for one of them, held back by the streamer&apos;s
        app itself</li>
          <li>The player menu has the webcam and the chat in every room</li>
        </ul>
  - version: 1.4.0
    unix-timestamp: 1797724800
    description:
      C: >-
        <ul>
          <li>Clips: save the last 15 seconds to 2 minutes of a session and make a video of it, wide or upright, with your friends,
        their controllers and their names in it</li>
          <li>A clip key of your own, also on a Stream Deck; emotes and entrances in clips, and more to add afterwards</li>
          <li>One link for everybody on the Host page, and three short steps when a friend cannot get in</li>
          <li>Going live on every Linux computer, also without a graphics card, and on Windows with older AMD cards</li>
          <li>The shop shows what you get, the same way for everything</li>
        </ul>
  - version: 1.3.9
    unix-timestamp: 1797638400
    description:
      C: >-
        <ul>
          <li>Every membership in the shop, also for supporters: Supporter, Streamer and Venue side by side, on a tab of their
        own.</li>
          <li>Give any membership to a friend, or pay once for your own: for 1, 3, 6 or 12 months, and it ends by itself.</li>
        </ul>
  - version: 1.3.8
    unix-timestamp: 1797638400
    description:
      C: >-
        <ul>
          <li>Phones, tablets and TVs: a live stream keeps its last seconds when it is stopped over a slow connection</li>
        </ul>
  - version: 1.3.7
    unix-timestamp: 1797552000
    description:
      C: >-
        <ul>
          <li>A faster start: the kept looks load beside the window, the shop when it first opens</li>
          <li>Looks come even on a busy day: a few downloads at a time, asked again soon when one fails</li>
          <li>You as your friends see you: your nameplate and your controller on the start page and in Friends</li>
          <li>The AppImage carries its update information for AppImage tools</li>
        </ul>
  - version: 1.3.6
    unix-timestamp: 1797552000
    description:
      C: >-
        <ul>
          <li>Smooth look pictures: each scene fades in over the last, without a flicker</li>
          <li>The shop shows you in its nameplates, whole sets and entrances, and a new look&apos;s controller skin first</li>
          <li>New this week plays the look&apos;s music; Bring your friends shows the whole Kindred set</li>
          <li>Every menu and dropdown in the app&apos;s own look</li>
        </ul>
  - version: 1.3.5
    unix-timestamp: 1797552000
    description:
      C: >-
        <ul>
          <li>The app answers at once again as it starts: since 1.3.0 it stopped answering until New this week appeared, on
        many Windows computers for good</li>
          <li>The shop shows single pieces and the memberships that unlock everything side by side, with the three monthly tiers
        and the year</li>
          <li>A calm shop: the cards on a shelf move only while you point at one</li>
        </ul>
  - version: 1.3.4
    unix-timestamp: 1797552000
    description:
      C: >-
        <ul>
          <li>The shop and Your style stay quick however many looks there are: pieces are drawn as they come into view, with
        a quiet placeholder until then</li>
          <li>Hear it: emote packs, entrances and a look&apos;s alerts play their sounds in the shop when you ask, never by
        themselves</li>
        </ul>
  - version: 1.3.3
    unix-timestamp: 1797552000
    description:
      C: >-
        <ul>
          <li>Gifts are never lost: keep a gift from a friend safe with an e-mail address of yours, and it is yours again on
        a new device</li>
          <li>Bought on Ko-fi lists the gifts you keep with your purchases</li>
          <li>A new look&apos;s emotes and entrance show at once, also when the app was running as it came out</li>
        </ul>
  - version: 1.3.2
    unix-timestamp: 1797465600
    description:
      C: >-
        <ul>
          <li>Your style: your nameplate, entrance and emotes on a settings page of their own, with emote sounds and emotes
        from the controller</li>
          <li>The shop shows what you get: a look&apos;s whole set, its scenes, alerts and music, every piece on its card, and
        entrances on a shelf of their own</li>
          <li>The full sets of the looks made for an existing skin bring that skin</li>
        </ul>
  - version: 1.3.1
    unix-timestamp: 1797465600
    description:
      C: >-
        <ul>
          <li>Nameplates, emote packs and entrances in the app again, in Controller skins, the friends list, chats and sessions</li>
          <li>The shop a button away: on the start page and in the page&apos;s top bar</li>
        </ul>
  - version: 1.3.0
    unix-timestamp: 1797465600
    description:
      C: >-
        <ul>
          <li>Emotes in a session: eight free ones and packs to collect, from the picker, the keys 1 to 8 or the controller</li>
          <li>Entrances: whoever comes in arrives over everybody&apos;s picture</li>
          <li>Nameplates round your picture and name, and the shop to browse for yourself or a friend</li>
          <li>Hear your friends press their buttons, and your controller where your friends look</li>
          <li>A look&apos;s whole set: look, controller skin, nameplate, emote pack and entrance</li>
        </ul>
  - version: 1.2.3
    unix-timestamp: 1797120000
    description:
      C: >-
        <ul>
          <li>Your supporter key stays yours: a host gets a proof from the looks server instead, which shows the heart and opens
        nothing</li>
          <li>A calm thank-you card after a good evening with friends, at most once a month</li>
          <li>A friend who cannot get in is told that the host&apos;s relay gets everybody in</li>
        </ul>
  - version: 1.2.2
    unix-timestamp: 1797033600
    description:
      C: >-
        <p>Friends&apos; controllers rest with their sticks centred on Windows, sharing This computer or a game computer, so
        games that add up every controller&apos;s sticks no longer walk by themselves.</p>
  - version: 1.2.1
    unix-timestamp: 1796947200
    description:
      C: >-
        <ul>
          <li>The OBS overlay is one 1920 × 1080 picture, the same at every size</li>
          <li>Players and the console can be dragged again while arranging in the browser</li>
          <li>Twitch elements start where nothing else is</li>
          <li>Xbox and PS4 controllers in white on the overlay</li>
        </ul>
  - version: 1.2.0
    unix-timestamp: 1796774400
    description:
      C: >-
        <ul>
          <li>Share something else while your friends stay in the room</li>
          <li>Change the bit rate while you play</li>
          <li>Choose whose sound your friends hear when you share This computer</li>
          <li>The weak connection note shows only when the picture actually suffers</li>
          <li>A TV&apos;s remote works everywhere in the Android app</li>
          <li>Give a friend a gift from the friends list</li>
          <li>Your Ko-fi purchases without codes, with your Ko-fi e-mail linked</li>
        </ul>
  - version: 1.1.0
    unix-timestamp: 1796342400
    description:
      C: >-
        <ul>
          <li>New: ControlTogether on phones, tablets and TVs, for Android and for iPhone and iPad</li>
          <li>Open in the app, for an invite opened in a phone&apos;s browser</li>
          <li>A new look every Friday</li>
          <li>Control a friend&apos;s screen with your fingers, in the browser</li>
          <li>Links start with controltogether://</li>
          <li>Only the webcam of who is talking, if you like</li>
        </ul>
  - version: 1.0.1
    unix-timestamp: 1796169600
    description:
      C: >-
        <ul>
          <li>New: how each of your guests is doing, while you host</li>
          <li>A key to show or hide the stream statistics</li>
          <li>No yellow border around a whole screen shared on Windows 10</li>
          <li>This computer&apos;s bit rate in steps of 1 Mbit/s</li>
          <li>The new look of the week comes with its controller skin</li>
        </ul>
  - version: 1.0.0
    unix-timestamp: 1796083200
    description:
      C: >-
        <ul>
          <li>New: control the game computer with your own mouse and keyboard, and let friends control it</li>
          <li>Your PlayStation controller stays one on a game computer, with its triggers, light bar, motion sensors and touchpad</li>
          <li>Couch co-op on a game computer: each controller its own player</li>
          <li>A game computer&apos;s picture in HEVC or AV1, and in HDR</li>
          <li>Your microphone in a SteamOS or Linux game computer&apos;s games</li>
          <li>The session and the room stay when a game computer&apos;s connection drops</li>
          <li>controltogether-pad, for CryptoPad: a console or game computer with the controller only</li>
          <li>More free colours for the PS4 and the Xbox controller</li>
        </ul>
  ContentRating:
    oars-1.1:
      social-chat: intense
      social-audio: intense
      money-purchasing: intense
---
