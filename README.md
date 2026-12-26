# Willow

A pixel art tree that lives on your desktop background. It bends in the wind, loses its leaves in autumn and grows them back in spring.

It follows the real season and the time of day. Birds land in it, a village lights its windows at dusk, and now and then somebody comes by: a guitarist, a child with a kite, a hedgehog. Leave it alone and it looks after itself, or open the panel and play with everything.

A live wallpaper for Wayland, written in Go and painted by the GPU.

![A child on the swing under the tree, with birds, butterflies and the village in the valley](assets/willow.gif)

## Start here

1. [Build it](#build-it-yourself) and run `./bin/willow`. The tree appears behind your windows.
2. Click the hill or the sky to open the panel, and drag the wind around.
3. Click the tree to shake it. Sweep the mouse for a breeze.
4. On the VISITORS page, press a name to call somebody.
5. Grow another tree with `./bin/willow replant oak`. Any word or number is a seed, and the same seed always grows the same tree.

![A whole year in ten seconds: blossom, summer, autumn leaves, snow, and blossom again](assets/year.gif)

## What's inside

| Part | What it does |
| --- | --- |
| Wind | Blows left, right, up and down, in gusts. Storm mode lets everything go wild, with driving rain or a blizzard, torn leaves and far lightning. |
| Tree | Grown from a seed, from sapling to full size. Set its height, gravity and how fast the leaves fall, and keep the trees you like. |
| Grass | How dense and tall the meadow is, how much it moves, and how many flowers grow. |
| Sky | Season, time and weather, on their own or set by hand. A time-lapse runs through a whole year in four minutes. |
| Birds | They fly in flocks, land in the tree and leave when you shake it. |
| Music | The tree moves to whatever your computer is playing. Kick, bass, snare, hi-hats and notes each move something else. |
| FX | Light through the crown, halos, haze, and looks with few colours such as `pocket`, `ink` and `sepia`. |
| Visitors | A picnic, a photographer, a child for the swing, a small plane, a train. In winter somebody builds a snowman, and it stays until it melts. |
| Animals | A nest in spring, a squirrel in autumn, an owl at night, a fox in the snow, a hedgehog at dusk. Butterflies on fine days, mushrooms after rain. |
| Rare things | Some come only every week or two. New Year's Eve has lanterns and fireworks. |

![Spring, autumn, winter and New Year's Eve](assets/seasons.png)

![The visitors page of the panel](assets/panel.png)

## Good to know

- It needs a Wayland desktop with layer-shell. It's made and tested on Hyprland, and should run on Sway and KDE Plasma. GNOME doesn't have layer-shell, so it won't work there.
- It uses about 6% of one CPU core on a laptop, at 60 frames a second. On battery it runs at 30, and on Hyprland it pauses while windows cover it or the screen is locked.
- It draws over other wallpaper programs. They're back when you quit.
- Too much movement? `willow set gentle on` makes everything move less and slower.
- The seasons are those of the northern hemisphere, and the weather is made up. Willow never goes online.
- Music mode listens to what the computer plays, never the microphone, and stores nothing. It needs `parec` and `pactl`. If the tree moves before you hear the beat, which happens with Bluetooth, raise DELAY.
- Visitors only come when it suits them. Nobody has a picnic in the rain, and a dim name in the panel tells you why.
- Settings and trees are kept in `~/.local/state/willow/state.json`.

## Commands

Everything in the panel also works from a terminal or a key binding, while the tree is running:

```sh
willow set wind -0.4          # -1 to 1, left to right
willow set season autumn      # or auto
willow set time 21:30         # or auto
willow set storm on
willow set mood cozy          # melancholic, epic, dreamy or none
willow visit train            # "visit none" sends everybody home
willow save                   # keep this tree
willow next                   # go through the kept ones
willow quit
```

`willow help` lists all of them. `willow render -o tree.gif` makes a picture or a short animation without a desktop; the pictures on this page were made that way. Add `-year -len 10` to see all four seasons in ten seconds.

## Build it yourself

You need [Go](https://go.dev/dl/) 1.27.5 or newer, a C compiler, `pkg-config`, and the development files for Wayland, EGL and OpenGL ES.

```sh
sudo pacman -S go gcc pkgconf wayland libglvnd                                  # Arch
sudo apt install gcc pkg-config libwayland-dev libegl-dev libgles-dev           # Debian, Ubuntu (Go from go.dev)
```

Then:

```sh
git clone https://github.com/aable0/willow.git && cd willow
go build -o bin/willow ./cmd/willow
./bin/willow
```

To start it with Hyprland, add `exec-once = /path/to/willow` to your config.

Run the tests with `go test ./...`. The code is split into `internal/sim` (the tree, wind and everybody on the hill), `internal/art` (the drawings), `internal/gpu` (the same picture, painted by the GPU), `internal/music` (listening), `internal/ui` (the panel), `internal/wl` (Wayland) and `internal/app`, which ties them together. There are no Go dependencies.

`WILLOW_CPU=1` paints without the GPU. It looks the same, only without the light effects.

## Credits

Most of the code was written with [Claude Code](https://claude.com/claude-code).

Wirt, Greg and Beatrice, who rest under the tree in autumn, are from *Over the Garden Wall* by Patrick McHale and belong to Cartoon Network. This is a fan project and has nothing to do with them.
