#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
# Build a throw-away MM root PKI for the lab (RFC 0001 draft, section "Certificates").
#
#   mkpki.sh OUTDIR
#
# Creates, with stock OpenSSL only:
#   root.crt     MM Root, name-constrained to .mm.internal + 200::/7 (critical)
#   krk.crt      regional intermediate, constrained to .krk.mm.internal
#   rogue.crt    an intermediate issued by mistake without constraints
#   leaf-*.crt   test leaves: valid, other region, foreign name, foreign IP, rogue
#
# Keys are written unencrypted: this is a lab, never use these keys for real.
# Real roots are generated in an HSM at a recorded ceremony (see the RFC).
set -euo pipefail
out=${1:?usage: mkpki.sh OUTDIR}
mkdir -p "$out"
cd "$out"

key() { openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:"$2" -out "$1.key" 2>/dev/null; }

cat > ext.cnf <<'CNF'
[root]
basicConstraints = critical, CA:true, pathlen:1
keyUsage = critical, keyCertSign, cRLSign
subjectKeyIdentifier = hash
nameConstraints = critical, permitted;DNS:.mm.internal, permitted;IP:200::/fe00::, permitted;IP:10.0.0.0/255.0.0.0
[krk]
basicConstraints = critical, CA:true, pathlen:0
keyUsage = critical, keyCertSign, cRLSign
subjectKeyIdentifier = hash
authorityKeyIdentifier = keyid
nameConstraints = critical, permitted;DNS:.krk.mm.internal, permitted;IP:300::/ff00::
[rogue]
basicConstraints = critical, CA:true, pathlen:0
keyUsage = critical, keyCertSign, cRLSign
subjectKeyIdentifier = hash
authorityKeyIdentifier = keyid
[leaf]
basicConstraints = critical, CA:false
keyUsage = critical, digitalSignature
extendedKeyUsage = serverAuth
authorityKeyIdentifier = keyid
subjectAltName = $ENV::SAN
CNF

export SAN="DNS:unused"
key root secp384r1
openssl req -x509 -new -key root.key -sha384 -days 7300 -subj "/O=MishMesh Network LAB/CN=MM Root LAB" \
  -config ext.cnf -extensions root -out root.crt 2>/dev/null

key krk prime256v1
openssl req -new -key krk.key -subj "/O=MishMesh Network LAB/CN=MM Region krk LAB" -out krk.csr 2>/dev/null
openssl x509 -req -in krk.csr -CA root.crt -CAkey root.key -CAcreateserial -sha384 -days 1095 \
  -extfile ext.cnf -extensions krk -out krk.crt 2>/dev/null

# leaf FILE SAN CN -- signed by the krk intermediate, as if its key were stolen for the bad ones
leaf() {
  key "leaf-$1" prime256v1
  openssl req -new -key "leaf-$1.key" -subj "/CN=$3" -out "leaf-$1.csr" 2>/dev/null
  SAN="$2" openssl x509 -req -in "leaf-$1.csr" -CA krk.crt -CAkey krk.key -CAcreateserial -sha256 -days 30 \
    -extfile ext.cnf -extensions leaf -out "leaf-$1.crt" 2>/dev/null
}
leaf ok "DNS:chat.krk.mm.internal, IP:300:1234:5678:9abc::1" chat.krk.mm.internal
leaf other-region "DNS:chat.waw.mm.internal" chat.waw.mm.internal
leaf foreign-name "DNS:www.google.com" www.google.com
leaf foreign-ip "IP:8.8.8.8" "MishMesh lab foreign IP"
# A wrongly issued intermediate with NO constraints of its own: only the root's
# constraints stand between it and the public internet.
key rogue prime256v1
openssl req -new -key rogue.key -subj "/O=MishMesh Network LAB/CN=Rogue intermediate LAB" -out rogue.csr 2>/dev/null
openssl x509 -req -in rogue.csr -CA root.crt -CAkey root.key -CAcreateserial -sha384 -days 30 \
  -extfile ext.cnf -extensions rogue -out rogue.crt 2>/dev/null
key leaf-rogue prime256v1
openssl req -new -key leaf-rogue.key -subj "/CN=www.google.com" -out leaf-rogue.csr 2>/dev/null
SAN="DNS:www.google.com" openssl x509 -req -in leaf-rogue.csr -CA rogue.crt -CAkey rogue.key -CAcreateserial \
  -sha256 -days 30 -extfile ext.cnf -extensions leaf -out leaf-rogue.crt 2>/dev/null
rm -f ./*.csr ./*.srl
echo "MM root lab PKI in $out"
