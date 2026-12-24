Third-party software in the pgsql folder

The files were taken unchanged from the PostgreSQL binaries for Windows that EDB builds, as published on Maven
Central (io.zonky.test.postgres:embedded-postgres-binaries-windows-amd64). Programs and libraries the trial does
not need were left out.

  PostgreSQL 18.7               PostgreSQL License      PostgreSQL.txt
  Snowball stemmers             BSD-3-Clause            Snowball.txt      (lib\dict_snowball.dll)
  ICU 77.1                      Unicode License V3      ICU.txt           (icudt77, icuin77, icuuc77)
  OpenSSL 3.5.9                 Apache License 2.0      OpenSSL.txt       (libcrypto-3-x64, libssl-3-x64)
  libxml2 2.15.4                MIT                     libxml2.txt
  zlib 1.4                      zlib License            zlib.txt          (zlib1)
  Zstandard 1.5.7               BSD-3-Clause            zstd.txt          (libzstd)
  LZ4 1.11.1                    BSD-2-Clause            lz4.txt           (liblz4)
  GNU libiconv 1.19             LGPL 2.1 or later       LGPL-2.1.txt      (libiconv-2)
  GNU gettext runtime 0.19.8    LGPL 2.1 or later       LGPL-2.1.txt      (libintl-9)
  Microsoft Visual C++ runtime  redistributable files of Visual Studio  (vcruntime140, vcruntime140_1, msvcp140)

The source code of GNU libiconv and GNU gettext is available from the same place as this package: the file
smartldar-VERSION-trial-lgpl-sources.zip of the release on https://github.com/HoneyMeta/SmartLDAR/releases .
Both are separate DLLs and can be replaced with versions of your own.
