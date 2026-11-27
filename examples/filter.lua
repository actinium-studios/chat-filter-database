-- Reference whole-word filter for Lua 5.1+ / LuaJIT / Luau.
-- Needs the generated files:  blocked.lua  and  normalization.lua
--
--   local Filter = require("filter")
--   local f = Filter.new(require("blocked"), require("normalization"))
--   local word = f:match("you are a b4dw0rd")   --> "badword" (or nil)
--
-- Limits compared to the Go version: no Unicode decomposition (accents come
-- from the fold table), marks are always stripped (Thai/Indic text with marks
-- will not match), and non-ASCII punctuation is treated as part of a word.

local Filter = {}
Filter.__index = Filter

local CHAR = (utf8 and utf8.charpattern) or "[%z\1-\127\194-\244][\128-\191]*"

local function codepoint(ch)
	local function b(i) return ch:byte(i) or 0x80 end
	local b1 = b(1)
	if b1 < 0x80 then return b1 end
	if b1 < 0xE0 then return (b1 - 0xC0) * 64 + (b(2) - 0x80) end
	if b1 < 0xF0 then return (b1 - 0xE0) * 4096 + (b(2) - 0x80) * 64 + (b(3) - 0x80) end
	return (b1 - 0xF0) * 262144 + (b(2) - 0x80) * 4096 + (b(3) - 0x80) * 64 + (b(4) - 0x80)
end

local function inRanges(cp, ranges)
	for i = 1, #ranges do
		if cp >= ranges[i][1] and cp <= ranges[i][2] then return true end
	end
	return false
end

local function charCount(s)
	local n = 0
	for _ in s:gmatch(CHAR) do n = n + 1 end
	return n
end

-- squeeze runs of the same character (character-aware, not byte-wise)
local function collapse(s)
	local out, prev = {}, nil
	for ch in s:gmatch(CHAR) do
		if ch ~= prev then out[#out + 1] = ch end
		prev = ch
	end
	return table.concat(out)
end

function Filter.new(blocked, rules)
	local self = setmetatable({ blocked = blocked, rules = rules, collapsed = {} }, Filter)
	for word in pairs(blocked) do
		local c = collapse(word)
		if charCount(c) >= rules.collapse_min_word_length then self.collapsed[c] = true end
	end
	return self
end

function Filter:normalize(text)
	local r, out = self.rules, {}
	for ch in text:gmatch(CHAR) do
		local cp = codepoint(ch)
		if not (inRanges(cp, r.invisible_ranges) or inRanges(cp, r.mark_ranges)) then
			local f = r.fold[ch] or ch:lower() -- lower() is ASCII-only; fold has both cases
			f = f:gsub(".", function(c) return r.leet[c] end)
			out[#out + 1] = f
		end
	end
	return (table.concat(out):gsub("%s+", " "))
end

function Filter:check(tok)
	if self.blocked[tok] then return tok end
	local c = collapse(tok)
	if charCount(c) >= self.rules.collapse_min_word_length and self.collapsed[c] then return c end
	return nil
end

-- Returns the blocked word that matched, or nil.
function Filter:match(text)
	local run = {}
	local function flushRun()
		if #run >= 2 then return self:check(table.concat(run)) end
		return nil
	end
	for tok in self:normalize(text):gmatch("[%w\128-\255]+") do
		local hit = self:check(tok)
		if hit then return hit end
		if charCount(tok) == 1 then
			run[#run + 1] = tok
		else
			hit = flushRun()
			if hit then return hit end
			run = {}
		end
	end
	return flushRun()
end

return Filter
