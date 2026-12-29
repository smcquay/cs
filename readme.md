# cs

concurrently calculate/verify checksums (cs)

It's a simpler version of shasum + md5sum, but concurrently and only with
support for md5, sha1, sha256, and sha512.

## usage

    # create checksums
    cs -a 256 < foo.txt
    cs foo.txt
    cs -a sha1 foo.txt foo.txt foo.txt > checksums.sha1

    # include regular files in directories and their subdirectories
    cs -r dir1 dir2 file3
    cs -r 'src/**/*.go'

    # verify
    cat checksums.sha1 | cs -c 
    cs -c checksums.sha1

    # both
    cs $(find ~/src/mcquay.me | grep  '\.go$') | cs -c

Use `-r` when creating checksums. It skips symlinks and special files.
Quote `**/*.go` to match Go files in the current directory and below, even
if your shell does not expand `**`. A file named by more than one argument
is included once per argument. Keep the output manifest outside the
directories being scanned.
