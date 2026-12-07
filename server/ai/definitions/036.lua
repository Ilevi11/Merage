-- AI 36: Freezing. Uses its authored attack slots for Bonfire, Low Health,
-- and Death Breath. The host schedules reuse and rolls for the latter two.
local machine = require("core.machine")

return machine.define({
    id = 36,
    name = "Freezing",
    family = "states",
    initial = "Init",
    variables = function() return {} end,
    states = {
        Init = { transitions = { { to = "Idle" } } },
        Idle = {
            transitions = {
                { to = "Say", check = function(ctx) return ctx:find_target() end },
                { to = "Say", check = function(ctx) return ctx:was_attacked() end },
            },
        },
        Say = {
            enter = function(ctx) ctx:announce_legacy(31, 200) end,
            transitions = { { to = "Battle" } },
        },
        Battle = {
            update = function(ctx) ctx:battle() end,
            transitions = {
                { to = "Init", check = function(ctx) return not ctx:is_in_combat() end },
            },
        },
    },
})
