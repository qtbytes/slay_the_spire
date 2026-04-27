package core

// This file is now a thin compatibility shim.
//
// The monolithic card implementation has been split into:
// - card_shared.go
// - card_ironclad.go
// - card_colorless.go
// - card_status.go
// - card_curse.go
//
// Keep this file present so any references to `core/card.go` remain valid in
// the repository history and editor navigation.
