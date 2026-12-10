set shell := ["zsh", "-cu"]

# Subproject commands live in their own justfiles; the root is only a workspace entry point.
mod go "src_go/justfile"
mod proto "src_proto/justfile"
mod ui "src_ui/justfile"
mod image "src_image/justfile"

default:
    @just --list
