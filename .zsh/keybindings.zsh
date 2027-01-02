# Bug: if the zsh-async prompt worker dies, the plugin's post-search `read -k -t` never times out: 100% CPU loop.
# Unsetting this flag skips that read; the HIGHLIGHT_TIMEOUT setting does not help.
unset _history_substring_search_zsh_5_9
bindkey -M emacs "$key_info[Up]" history-substring-search-up
bindkey -M emacs "$key_info[Down]" history-substring-search-down
#bindkey -M emacs "$key_info[Control]K" backward-kill-line
#bindkey -M emacs "$key_info[Control]V$key_info[Control]V" edit-command-line
#bindkey -M emacs "^_" pound-toggle
bindkey -M emacs "\e[1;3D" backward-word
bindkey -M emacs "\e[1;3C" forward-word
