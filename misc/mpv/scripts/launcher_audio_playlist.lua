-- Auto-refresh ModernX playlist overlay for launcher audio runner.
--
-- ModernX provides a script-message "osc-playlist" which shows a snapshot of the
-- current playlist. The launcher audio runner wants this visible and up-to-date
-- when the current item changes.
--
-- Enabled by runners/audio.sh (not auto-loaded for all mpv usage).

local mp = require "mp"

local enabled = (mp.get_property_native("playlist-count", 0) or 0) > 0
local dur = 3600 -- seconds; long-lived overlay

local function show()
  if not enabled then
    return
  end
  -- playlist-pos is -1 before playback starts; ModernX would show [0/N].
  local pos = mp.get_property_number("playlist-pos", -1)
  if not pos or pos < 0 then
    return
  end
  mp.commandv("script-message", "osc-playlist", tostring(dur))
end

-- Re-show once a file is loaded (ensures pos is valid).
mp.register_event("file-loaded", show)

-- Refresh when playlist position changes (next/prev/autoadvance).
mp.observe_property("playlist-pos", "number", function()
  show()
end)

