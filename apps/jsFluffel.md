---
layout: app

permalink: /jsFluffel/
description: "Raise your own little pixel pet, in real time"
license: "LicenseRef-proprietaryLicenseRef-proprietary"

icons:
  - jsFluffel/icons/128x128/jsFluffel.png
screenshots:
- https://www.budbrain.de/budbrain-software/images/linux/fluffel-1-room.png

authors:

links:
  - type: Download
    url: https://www.budbrain.de/appimage/jsfluffel-x86_64.AppImage

desktop:
  Desktop Entry:
    Type: Application
    Name: Fluffel
    GenericName: Virtual Pet
    GenericName[de]: Virtuelles Haustier
    Comment: Raise your own little pixel pet, in real time
    Comment[de]: Zieh dein eigenes kleines Pixel-Haustier groß, in Echtzeit
    Exec: jsFluffel
    Icon: jsFluffel
    Terminal: false
    Categories: Game
    Keywords: pet
    Keywords[de]: Haustier
    StartupNotify: true
    StartupWMClass: jsFluffel
    X-AppImage-Version: 1.3.1
  AppImageHub:
    X-AppImage-UpdateInformation: zsync|https://www.budbrain.de/appimage/jsfluffel-x86_64.AppImage.zsync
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
  ID: de.budbrain.jsFluffel
  Name:
    C: Fluffel
  Summary:
    C: Raise your own little pixel pet, in real time
    de: Zieh dein eigenes kleines Pixel-Haustier groß, in Echtzeit
  Description:
    C: >-
      <p>Every egg hatches into a surprise: a bunny, a little bear, a kitten, a tiny dragon or a lamb, each with its own colours
      and character. Feed it, bathe it, cuddle it, and watch it grow up day by day, in real time.</p>
  
      <ul>
        <li>A whole house to furnish, with a kitchen, a garden, an orchard and a field</li>
        <li>Forests where you plant trees, fell them and build furniture from the wood</li>
        <li>Cook, sew and do woodwork, and get better at it the more you practise</li>
        <li>Hens, cows, pigs, goats and angora bunnies in the cellar</li>
        <li>Mini games to win food, coins, furniture and clothes</li>
        <li>Visitors, a sweetheart and a family that grows</li>
        <li>Weather and seasons that follow the real clock</li>
      </ul>
    de: >-
      <p>Aus jedem Ei schlüpft eine Überraschung: ein Hase, ein Bärchen, ein Kätzchen, ein kleiner Drache oder ein Schäfchen,
      jedes mit eigenen Farben und eigenem Charakter. Füttere es, bade es, schmuse mit ihm und sieh zu, wie es Tag für Tag groß
      wird, in Echtzeit.</p>
  
      <ul>
        <li>Ein ganzes Haus zum Einrichten, mit Küche, Garten, Obstgarten und Feld</li>
        <li>Wälder zum Bäumepflanzen und Holzfällen, Möbel aus dem eigenen Holz</li>
        <li>Kochen, Schneidern und Möbelbau – mit jeder Übung wird man besser</li>
        <li>Hühner, Kühe, Schweine, Ziegen und Angorahasen im Keller</li>
        <li>Minispiele für Futter, Münzen, Möbel und Kleidung</li>
        <li>Besuch, ein Schatz und eine Familie, die wächst</li>
        <li>Wetter und Jahreszeiten nach der echten Uhr</li>
      </ul>
  ProjectLicense: LicenseRef-proprietary
  Url:
    homepage: https://www.budbrain.de
  Launchable:
    desktop-id:
    - de.budbrain.jsFluffel.desktop
  Screenshots:
  - default: true
    caption:
      C: Your pet at home, warmly dressed for winter
      de: Dein Haustier zu Hause, warm angezogen für den Winter
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/fluffel-1-room.png
      lang: C
  - caption:
      C: Grow vegetables and flowers in the garden
      de: Gemüse und Blumen im Garten ziehen
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/fluffel-2-garden.png
      lang: C
  - caption:
      C: Dress up your pet in the wardrobe
      de: Im Kleiderschrank wird dein Haustier angezogen
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/fluffel-3-wardrobe.png
      lang: C
  - caption:
      C: Mini games to win food and coins
      de: Minispiele für Futter und Münzen
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/fluffel-4-minigames.png
      lang: C
  - caption:
      C: A sweetheart moves in, and an egg lies in the nest
      de: Ein Schatz zieht ein, und im Nest liegt ein Ei
    thumbnails: []
    source-image:
      url: https://www.budbrain.de/budbrain-software/images/linux/fluffel-5-family.png
      lang: C
  Releases:
  - version: 1.3.1
    unix-timestamp: 1796169600
    description:
      C: >-
        <ul>
          <li>New: a mine where moles dig out a storeroom.</li>
          <li>New: a pony stable, feeding your pets, new decorations to win, a livelier sky.</li>
          <li>Small improvements and bug fixes.</li>
        </ul>
  - version: 1.3.0
    unix-timestamp: 1795996800
    description:
      C: >-
        <ul>
          <li>New: an elevator and an upstairs with attic rooms and a balcony.</li>
          <li>New: effects list, cheesy dishes, furniture outdoors, bigger stacks.</li>
          <li>Small improvements and bug fixes.</li>
        </ul>
  - version: 1.2.9
    unix-timestamp: 1795824000
    description:
      C: >-
        <ul>
          <li>New: garlic soup, and visitors run from the smell.</li>
          <li>Rocking horse and rocking chair now really rock.</li>
          <li>Small improvements and many fixes.</li>
        </ul>
  - version: 1.2.8
    unix-timestamp: 1795564800
    description:
      C: >-
        <ul>
          <li>New: an auction house at the computer desk.</li>
          <li>Build sofas, chairs, tables and a glass cabinet.</li>
          <li>New: dollhouse, doll, vanity table and more ways to play.</li>
        </ul>
  - version: 1.2.7
    unix-timestamp: 1795478400
    description:
      C: >-
        <ul>
          <li>New dogs: dachshund, malamute and shepherd.</li>
          <li>New: the parents&apos; house, lamps, toys and a basketball hoop.</li>
          <li>Your little one talks, rides pets and gets up to more mischief.</li>
        </ul>
  - version: 1.2.6
    unix-timestamp: 1795046400
    description:
      C: >-
        <p>Everything looks better: light and shadow, lamplight in the evening, a glass shower, mirrors and shiny floors, and
        leaves and fireflies outside. Every animal and every object has its own sound. The barn gets a billy goat, lanterns
        and young animals that grow up first, and eggs left lying in the hen house hatch into chicks.</p>
  - version: 1.2.5
    unix-timestamp: 1794700800
    description:
      C: >-
        <p>Rats move into the house: they gnaw holes and nibble at eggs and crumbs — catch them alive in traps from the octopus
        and set them free in the forest. On Market Street the tortoise opens a juice bar whose juices let a need drop more slowly
        for two days. Barns get dirty and need mucking out, a feeding trough takes hay from your own field, and food left too
        long spoils in the fridge. A beaver lives in the forest, birds visit the garden, angora rabbits come in several colours,
        and every pet has been redrawn with a walk of its own.</p>
  - version: 1.2.4
    unix-timestamp: 1794700800
    description:
      C: >-
        <p>Two forests to the left of the orchard: plant oak, birch, spruce and maple, let them grow and fell them properly
        — the logs become furniture at the new workbench. Fridges and freezers can be upgraded for more space, and a pantry
        shelf holds everything that needs no cooling. Three new minigames, cooking and tailoring all the way to level 99, every
        fruit tree and berry bush looks different, and sport and play now affect your pet. Plays better with touch and on wide
        screens.</p>
  - version: 1.2.3
    unix-timestamp: 1794528000
    description:
      C: >-
        <p>Next door to the porch lies Market Street with the octopus&apos;s trading post: she buys your harvest, eggs, milk,
        cooking and tailoring and pays more the more often you sell to her. A rooster now joins the hens, now and then a fox
        sneaks into the henhouse, and surplus animals can be sold in the shop. Floors and walls now look right on wide screens.</p>
  - version: 1.2.2
    unix-timestamp: 1794355200
    description:
      C: >-
        <p>Angora rabbits and goats move into the cellar: goat milk becomes cheese and new recipes, and the wool turns into
        scarves, hats and sweaters at the new loom. Christmas decorations in the shop, a family book with visits from Mum and
        Dad, and little ones can go to bed at any time.</p>
  - version: 1.2.1
    unix-timestamp: 1794182400
    description:
      C: >-
        <p>Bug fixes and improvements that make the game run more smoothly.</p>
  - version: 1.2.0
    unix-timestamp: 1794182400
    description:
      C: >-
        <p>A whole farm to grow: orchard, berry garden and a vegetable patch full of new recipes.</p>
  
        <ul>
          <li>Choose whether your pet is a boy or a girl, and find the right sweetheart.</li>
          <li>Cooking and gardening now go all the way to level 99.</li>
          <li>Apple, pear, cherry, orange and more trees, new berry bushes and 17 vegetables.</li>
          <li>About 60 new recipes, from tomato soup and pizza to a garden feast.</li>
          <li>Finish all ten daily quests for a golden chest full of coins.</li>
          <li>Your food really sits in the fridge, and a freezer holds even more.</li>
          <li>Your pet stays awake much longer before getting tired.</li>
        </ul>
  - version: 1.1.0
    unix-timestamp: 1794096000
    description:
      C: >-
        <p>Your barn, garden and kitchen grow, and there is something new to do every day.</p>
  
        <ul>
          <li>Eggs, milk cans and truffles wait in the barn, collected with a click.</li>
          <li>13 new recipes with eggs, milk and berries, plus berry bushes in the garden.</li>
          <li>Ten random quests every day: collect, make, sell and earn a few coins.</li>
          <li>Gym equipment, trips to the toilet and shelves for small things.</li>
        </ul>
  - version: 1.0.0
    unix-timestamp: 1793923200
    description:
      C: >-
        <p>First release.</p>
  ContentRating:
    oars-1.1: {}
---
