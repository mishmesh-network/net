# Writing a router driver

See [`drivers/README.md`](https://github.com/mishmesh-network/net/blob/main/drivers/README.md) for the interface. A driver must: detect the model, log in, apply the MishMesh plan (SSID, key, channel, AP mode, WPS off, remote admin off, new admin password), and verify the result by scanning the air. Drivers must never log credentials. ISP routers with TR-069 may be reset remotely by the ISP; the Box detects a disappearing SSID and reapplies the plan.
