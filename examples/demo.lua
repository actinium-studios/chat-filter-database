-- Run from a folder containing blocked.lua, normalization.lua and filter.lua:
--   lua demo.lua
local Filter = require("filter")
local f = Filter.new(require("blocked"), require("normalization"))

for _, s in ipairs({ "hello world", "you are a b4dw0rd", "b.a.d.w.o.r.d", "classic" }) do
	print(s, "->", f:match(s) or "ok")
end
