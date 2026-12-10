# Security and privacy

- **Identity**: one master key per node in a secure element (ATECC608B or TPM 2.0) signs the Yggdrasil key and the optional Reticulum identity. Node certificates are signed offline by Anchors (web of trust), not by a central server.
- **Registry**: stores only public keys and an approximate location (300 to 500 m hexagon).
- **Router credentials**: never sent to a MishMesh server in clear text. They are typed either on the Box's local setup page or on the web flasher, which builds the personal image inside the browser (see [provisioning](provisioning.md)). After setup the Box sets a new random admin password and disables WPS and remote administration.
- **Encrypted between nodes**: Yggdrasil encrypts end to end between Boxes; WireGuard protects bridges; access SSIDs use WPA2/WPA3.
- **Amateur bands**: encryption is prohibited (ITU Radio Regulations, Art. 25.2A); amateur bridges carry only unencrypted content and only with a licence.
- **Updates**: signed images, A/B partitions, rollback.
- **Abuse**: rate limits per identity, local reputation, moderation tools for the notice board.
- **Data minimisation**: no logs of user content; metrics are aggregated. GDPR applies to any operator data.
