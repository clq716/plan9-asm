// Copyright 2026 The Erigon Authors
// This file is part of Erigon.
//
// Erigon is free software: you can redistribute it and/or modify
// it under the terms of the GNU Lesser General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// Erigon is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Lesser General Public License for more details.
//
// You should have received a copy of the GNU Lesser General Public License
// along with Erigon. If not, see <http://www.gnu.org/licenses/>.

package vm

// jumpdestBitmapSSE4 writes the JUMPDEST bits of the given number (at least 1) of 32-byte steps
// of code to out (4 bytes per step) and returns the offset past the last step at which the next
// instruction starts (0..32). tab is a scratch table initialized from sse4TabInit.
//
//go:noescape
func jumpdestBitmapSSE4(code *byte, steps int, tab *byte, out *uint64) (entry int)
