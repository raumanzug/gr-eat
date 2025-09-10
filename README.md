This is the cli tool for a
[library](https://github.com/disintegration/imageorient)
which rearrange jpeg images so that software that are not aware
of orientation tag in jpeg's metadata works correctly.

Beware, all EXIF and similar meta data are destroyed by this tool!

Use it as follows:

	gr-eat -i <input jpeg file> -o <output jpeg file>

