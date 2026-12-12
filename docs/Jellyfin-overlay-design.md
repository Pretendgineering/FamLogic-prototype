# Launcher reminders over Jellyfin: design recommendation

Status: **design only**. Nothing here is built. A small feasibility spike on real TVs comes
before any implementation, and the choices marked *proposal* need Taylor's go-ahead.

## Goal

While a movie plays in Jellyfin on an Android or Google TV (or an Android wall/counter display)
running FamLogic Launcher, show short FamLogic reminders and messages on top of the video,
without pausing, stealing focus or showing anything the display isn't allowed to show.

## What exists today (checked in the source, not on a device)

- The Launcher already reads its board from the server (`/api/display/board`): TV messages,
  quiet time and what the display may show under its own per-display permissions (0.97).
  A shared display acts as itself, never as a person.
- It already asks for **draw over other apps** (`SYSTEM_ALERT_WINDOW`) on kids' tablets, for
  screen time (`ScreenGuard.canBringBack`), and lists Jellyfin among the apps it suggests.
- There is no overlay window, no playback detection and no Jellyfin integration.

## Three ways to do it

| | How | For | Against |
|---|---|---|---|
| 1. Android notification | Post an ordinary notification | Simplest; the OS decides | Most TV launchers don't show heads-up notifications over full-screen video; can't be relied on |
| 2. Launcher overlay | A small window of type `TYPE_APPLICATION_OVERLAY`, drawn by the Launcher over whatever app is in front | Works with any app, not only Jellyfin; looks like FamLogic; no Jellyfin credentials | Needs the user to grant "draw over other apps" (some TVs hide that setting); Android can hide overlays; needs the Launcher alive in the background (a foreground service with a visible reason) |
| 3. Jellyfin `DisplayMessage` | The server sends a session command through Jellyfin's API | No Android permission; Jellyfin draws it | Needs a Jellyfin API key with remote-control rights; whether the Android TV client actually shows it over video is untested; Jellyfin-only |

## Recommendation

**Option 2, the Launcher overlay, as the main path**, with option 3 as an optional extra only
if the spike shows the Jellyfin Android TV client displays `DisplayMessage` over playback.
Option 1 stays as the fallback when the overlay permission is missing (and is honest about
probably not showing over video).

Why: it's one capability that also covers other video apps, it keeps family data inside
FamLogic (no Jellyfin token, no viewing history), and the permission is already part of the
Launcher's setup on kids' tablets.

## How it would behave (*proposal*)

- Off by default, switched on **per display** in its settings.
- A small themed card in a corner (choice of corner), shown for a few seconds, then gone;
  at most one at a time and a limit per hour. No sound unless a setting says so.
- Never pauses, seeks, lowers volume or takes remote focus. A press of a chosen key
  (e.g. long-press Back) hides it; nothing traps input.
- **Movie mode**: hold everything except urgent items until playback ends, then show a
  short summary. Urgent items (SOS) still show, but are not described as emergency-grade.
- Only what the display may show: its own permissions, its audience, family-wide items.
  On a shared TV, a person's private reminder shows as a privacy-safe summary or not at all.
- Nothing about what's playing is sent to the server or logged.

## Detecting "something is playing"

Two candidates, both to be tried in the spike:

1. Usage access (already used for screen time) to see which app is in front.
2. `MediaSessionManager.getActiveSessions` via a notification listener, to see whether a
   session is playing.

If neither is reliable on a device, the overlay simply shows reminders whenever it's on,
rather than guessing.

## Permissions and platform limits

- `SYSTEM_ALERT_WINDOW`: granted by the person in Android settings; can be refused or
  revoked. Some TV firmware hides the screen; then option 1 is used and setup says so.
- Background work: a foreground service with a persistent notification while the overlay
  is on, started only from the Launcher in the foreground (Android 12+ rules); no
  privileged or hidden service.
- Android 12+ blocks touches passing through some overlays: the card takes no touches,
  which also keeps it from interfering with remote input.
- DRM/HDR: overlays sit above protected video on most devices, but some may hide them or
  drop out of HDR; part of the spike.

## Feasibility spike (before any build)

On at least two devices (a Google TV stick and an Android TV box), with the current Jellyfin
Android TV client and a non-private test video:

1. Grant the overlay permission and draw a test card over playback: visible? Over HDR?
2. Does the card affect playback, subtitles or remote focus?
3. Can the Launcher's service stay alive while Jellyfin is in front? What kills it?
4. Usage access and media sessions: which tells us reliably that video is playing?
5. Jellyfin `DisplayMessage` from a test server: shown over playback or not?

Record the results in this file before deciding to build.

## Incremental plan, if the spike passes

1. Per-display switch, overlay service and a test card from the server (test data only).
2. Board messages and reminders through the display's existing permission filter.
3. Movie mode and rate limits.
4. Optional Jellyfin `DisplayMessage` path, behind its own setting and a least-privilege key.

Tests at each step: permission denied or revoked, display offline and reconnecting, process
killed, bursts of messages, quiet hours, display reassigned to another group, private items
on a shared TV.

## Questions for Taylor once the spike is done

- Corner and duration defaults, and whether urgent items may make a sound.
- Whether movie mode should be the default when the overlay is on.
