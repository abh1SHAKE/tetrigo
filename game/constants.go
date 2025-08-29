// dimensions, colors, speed, shapes

package game

import "image/color"

const (
	Rows = 20
	Cols = 20
	BlockSize = 30
)

const InitialSpeed = 30 // piece drop speed (lower is faster)

// Tetromino shapes (4 x 4 matrices)
var Tetrominoes = [][][]int {
	// I
	{
		{0, 0, 0, 0},
		{1, 1, 1, 1},
		{0, 0, 0, 0},
		{0, 0, 0, 0},
	},
	// O
	{
		{1, 1},
		{1, 1},
	},
	// T
	{
		{0, 1, 0},
		{1, 1, 1},
		{0, 0, 0},
	},
	// J
	{
		{0, 0, 1},
		{1, 1, 1},
		{0, 0, 0},
	},
	// L
	{
		{1, 0, 0},
		{1, 1, 1},
		{0, 0, 0},
	},
	// S
	{
		{0, 1, 1},
		{1, 1, 0},
		{0, 0, 0},
	},
	// Z
	{
		{1, 1, 0},
		{0, 1, 1},
		{0, 0, 0},
	},
}

var PieceColors = []color.RGBA {
	{0, 255, 255, 255}, // I - Cyan
	{255, 255, 0, 255}, // O - Yellow
	{128, 0, 128, 255}, // T - Purple
	{255, 165, 0, 255}, // L - Orange
    {0, 0, 255, 255},   // J - Blue
    {0, 255, 0, 255},   // S - Green
    {255, 0, 0, 255},   // Z - Red
}