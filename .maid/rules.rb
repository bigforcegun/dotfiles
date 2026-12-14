# frozen_string_literal: true

# Maid rules for ~/Downloads on macOS.
#
# Layout:
#   ~/Downloads/<loose items>              fresh downloads, untouched for GRACE_HOURS
#   ~/Downloads/<category>/                sorted, in use (activity within IDLE_DAYS)
#   ~/Downloads/archive/<year>/<category>/ idle for IDLE_DAYS; year = year of last activity
#
# Flow per run (order matters, each step skips what an earlier step handled):
#   1. trash partial downloads older than PARTIAL_DAYS
#   2. trash zip junk (__MACOSX) and folders with no real files
#   3. trash duplicate files (loose + category dirs), keep the shortest name
#   4. trash duplicate folders (loose + folders/), keep the shortest name
#   5. loose items: idle -> archive, otherwise -> <category>/
#   6. category items idle -> archive
#
# Never touched: hidden files, `Telegram Desktop/`, anything with activity in the last GRACE_HOURS
# (runs are hourly; a fresh "x (1).pdf" must not vanish while you use it).
# The archive is never cleaned automatically: delete whole years by hand.
#
# Activity signal = newest of birthtime (arrival), mtime and kMDItemLastUsedDate (Maid `used_at`).
# Moving a file does not change any of them, so sorting does not reset the clock.
# Not used on purpose: atime (bumped by Spotlight/Quick Look/scans), kMDItemDateAdded and
# kMDItemWhereFroms (mdls returns null for ~/Downloads on this Mac).
#
# Env overrides exist for testing on a fixture: MAID_DOWNLOADS, MAID_IDLE_DAYS, MAID_GRACE_HOURS.

require 'digest'
require 'find'
require 'set'

DOWNLOADS = File.expand_path(ENV.fetch('MAID_DOWNLOADS', '~/Downloads'))
ARCHIVE = File.join(DOWNLOADS, 'archive')
IDLE_DAYS = Integer(ENV.fetch('MAID_IDLE_DAYS', '365'))
GRACE_HOURS = Integer(ENV.fetch('MAID_GRACE_HOURS', '24'))
PARTIAL_DAYS = 3
DAY = 86_400

PARTIAL_EXTS = %w[crdownload part download opdownload partial].freeze
# Directories macOS presents as single files.
BUNDLE_EXTS = %w[app pkg bundle].freeze
# Finder / zip leftovers: ignored when comparing or dating folders.
JUNK_NAMES = %w[.DS_Store __MACOSX].freeze
COMPOUND_EXTS = %w[tar.gz tar.xz tar.bz2 tar.zst].freeze

CATEGORIES = {
  'installers' => %w[dmg pkg app exe msi deb apk apkm xapk crx jar appimage],
  'documents' => %w[pdf doc docx odt rtf rtb txt md pages key pptx ppt eml ics],
  'tables' => %w[xls xlsx numbers csv],
  'books' => %w[epub fb2 mobi djvu cbz cbr],
  'images' => %w[png jpg jpeg gif webp heic svg tif tiff bmp png~ kra pxo psd],
  'video' => %w[mp4 mov m4v mkv webm avi],
  'audio' => %w[mp3 m4a ogg wav flac amr opus],
  'archives' => %w[zip 7z rar tar.gz tgz tar.xz tar.bz2 tar.zst gz],
  'fonts' => %w[ttf otf ttc woff woff2],
  'data' => %w[json sql log html har xml yaml yml],
  'torrents' => %w[torrent]
}.freeze
EXT_TO_CATEGORY = CATEGORIES.flat_map { |cat, exts| exts.map { |e| [e, cat] } }.to_h.freeze
CATEGORY_DIRS = (CATEGORIES.keys + %w[other folders]).freeze
# Root names that are structure, not downloads.
RESERVED = (['archive', 'Telegram Desktop'] + CATEGORY_DIRS).freeze

# Per-run state: paths already trashed/moved (so dry-run output is not doubled) and counters.
DL_HANDLED = Set.new
DL_STATS = Hash.new(0)
DL_ACTIVITY = {}

# --- classification -------------------------------------------------------

def dl_ext(path)
  name = File.basename(path).downcase
  COMPOUND_EXTS.find { |e| name.end_with?(".#{e}") } || File.extname(name).delete_prefix('.')
end

def dl_bundle?(path)
  File.directory?(path) && !File.symlink?(path) && BUNDLE_EXTS.include?(dl_ext(path))
end

def dl_folder?(path)
  File.directory?(path) && !File.symlink?(path) && !dl_bundle?(path)
end

def dl_partial?(path)
  PARTIAL_EXTS.include?(dl_ext(path))
end

def dl_category(path)
  return 'folders' if dl_folder?(path)

  EXT_TO_CATEGORY.fetch(dl_ext(path), 'other')
end

# Visible children of a dir, minus symlinks and anything handled earlier in this run.
def dl_children(dir)
  return [] unless File.directory?(dir)

  Dir.children(dir)
     .reject { |name| name.start_with?('.') }
     .map { |name| File.join(dir, name) }
     .reject { |path| File.symlink?(path) || DL_HANDLED.include?(path) }
     .sort
end

# Loose items in the root: fresh downloads not sorted yet.
def dl_loose
  dl_children(DOWNLOADS).reject { |path| RESERVED.include?(File.basename(path)) }
end

# Loose items that are not still downloading.
def dl_loose_settled
  dl_loose.reject { |path| dl_partial?(path) }
end

# Items already sorted into root category dirs.
def dl_sorted(categories = CATEGORY_DIRS)
  categories.flat_map { |cat| dl_children(File.join(DOWNLOADS, cat)) }
end

# Real files inside a folder, skipping Finder/zip junk.
def dl_tree_files(dir)
  found = []
  Find.find(dir) do |path|
    if JUNK_NAMES.include?(File.basename(path))
      Find.prune if File.directory?(path)
      next
    end
    found << path if File.file?(path) && !File.symlink?(path)
  end
  found
end

# --- age ------------------------------------------------------------------

def dl_idle_cutoff
  Time.now - (IDLE_DAYS * DAY)
end

# Newest sign of life. A folder's own mtime is skipped: Finder bumps it by rewriting .DS_Store.
def dl_last_activity(path)
  DL_ACTIVITY[path] ||= begin
    stamps = [File.birthtime(path)]
    stamps += dl_folder?(path) ? dl_tree_files(path).map { |f| File.mtime(f) } : [File.mtime(path)]
    latest = stamps.max
    # Fresh enough already: skip the mdls call.
    latest > dl_idle_cutoff ? latest : [latest, used_at(path)].compact.max
  end
end

# Arrived, changed or opened within GRACE_HOURS: no rule may touch it yet.
def dl_fresh?(path)
  dl_last_activity(path) > Time.now - (GRACE_HOURS * 3600)
end

def dl_idle?(path)
  dl_last_activity(path) < dl_idle_cutoff
end

# Zip/DOS artifacts carry 1980-ish stamps: do not invent an archive year for them.
def dl_year_label(path)
  year = dl_last_activity(path).year
  year < 2000 ? 'undated' : year.to_s
end

# --- content identity -----------------------------------------------------

# Cheap pre-check: size for files, file count + total size for trees.
def dl_signature(path)
  return [:file, File.size(path)] if File.file?(path)

  files = dl_tree_files(path)
  [:tree, files.size, files.sum { |f| File.size(f) }]
end

def dl_digest(path)
  return Digest::SHA256.file(path).hexdigest if File.file?(path)

  entries = dl_tree_files(path).map { |f| [f.delete_prefix("#{path}/"), Digest::SHA256.file(f).hexdigest] }
  Digest::SHA256.hexdigest(entries.sort.inspect)
end

def dl_same_content?(a, b)
  dl_signature(a) == dl_signature(b) && dl_digest(a) == dl_digest(b)
end

# --- actions --------------------------------------------------------------

def dl_discard(path, reason)
  DL_HANDLED << path
  DL_STATS[:trashed] += 1
  log("#{reason}: #{path}")
  trash(path)
end

# Keep the copy with the shortest name ("x.pdf" beats "x (1).pdf"), trash the rest.
def dl_trash_duplicates(paths)
  paths.group_by { |p| dl_signature(p) }.each_value do |same_size|
    next if same_size.size < 2

    same_size.group_by { |p| dl_digest(p) }.each_value do |copies|
      next if copies.size < 2

      keep, *extra = copies.sort_by { |p| [File.basename(p).length, File.basename(p), p] }
      # A fresh extra copy waits out the grace period; it is caught on a later run.
      extra.reject { |p| dl_fresh?(p) }.each { |p| dl_discard(p, "duplicate of #{keep}") }
    end
  end
end

# "name.ext" -> "name (2).ext", "name (3).ext", ... first one that does not exist.
def dl_free_name(target)
  dir = File.dirname(target)
  base = File.basename(target)
  ext_len = File.directory?(target) ? 0 : dl_ext(base).length
  stem = ext_len.zero? ? base : base[0...-(ext_len + 1)]
  suffix = base[stem.length..]
  (2..).each do |n|
    candidate = File.join(dir, "#{stem} (#{n})#{suffix}")
    return candidate unless File.exist?(candidate)
  end
end

# Move into dest_dir without ever overwriting: identical target -> trash the source,
# different target -> "name (2).ext".
def dl_place(path, dest_dir, stat)
  target = File.join(dest_dir, File.basename(path))
  if File.exist?(target)
    return dl_discard(path, "already in #{dest_dir} as #{File.basename(target)}") if dl_same_content?(path, target)

    target = dl_free_name(target)
  end
  DL_HANDLED << path
  DL_STATS[stat] += 1
  rename(path, target)
end

def dl_archive(path)
  dl_place(path, File.join(ARCHIVE, dl_year_label(path), dl_category(path)), :archived)
end

def dl_sort(path)
  dl_place(path, File.join(DOWNLOADS, dl_category(path)), :sorted)
end

# --- rules ----------------------------------------------------------------

Maid.rules do
  rule 'Trash stale partial downloads' do
    dl_loose
      .select { |p| dl_partial?(p) && File.mtime(p) < Time.now - (PARTIAL_DAYS * DAY) }
      .each { |p| dl_discard(p, 'stale partial download') }
  end

  rule 'Trash zip junk and empty folders' do
    (dl_loose_settled + dl_sorted(['folders'])).reject { |p| dl_fresh?(p) }.each do |p|
      if File.basename(p) == '__MACOSX'
        dl_discard(p, 'zip junk')
      elsif dl_folder?(p) && dl_tree_files(p).empty?
        dl_discard(p, 'empty folder')
      end
    end
  end

  rule 'Trash duplicate files' do
    candidates = (dl_loose_settled + dl_sorted(CATEGORY_DIRS - ['folders']))
    dl_trash_duplicates(candidates.select { |p| File.file?(p) && File.size(p).positive? })
  end

  rule 'Trash duplicate folders' do
    dl_trash_duplicates((dl_loose_settled + dl_sorted(['folders'])).select { |p| dl_folder?(p) })
  end

  rule 'Sort loose items into categories' do
    dl_loose_settled.reject { |p| dl_fresh?(p) }.each do |p|
      dl_idle?(p) ? dl_archive(p) : dl_sort(p)
    end
  end

  rule "Archive category items idle for #{IDLE_DAYS} days" do
    dl_sorted.select { |p| dl_idle?(p) }.each { |p| dl_archive(p) }
  end

  rule 'Notify' do
    next if @file_options&.dig(:noop) || DL_STATS.empty?

    text = DL_STATS.map { |k, v| "#{k} #{v}" }.join(', ')
    system('osascript', '-e', "display notification #{text.inspect} with title \"Maid\"")
  end
end
