
-- ----- SOURCE (port 3307) -----
INSTALL PLUGIN rpl_semi_sync_source SONAME 'semisync_source.so';
SET GLOBAL rpl_semi_sync_source_enabled = ON;
SET GLOBAL rpl_semi_sync_source_timeout = 10000;

-- ----- REPLICA (port 3309) -----
INSTALL PLUGIN rpl_semi_sync_replica SONAME 'semisync_replica.so';
SET GLOBAL rpl_semi_sync_replica_enabled = ON;
-- Restart the IO thread so it registers as a semi-sync replica with the source.
STOP REPLICA IO_THREAD;
START REPLICA IO_THREAD;

-- Verify on the SOURCE:
--   SHOW STATUS LIKE 'Rpl_semi_sync_source_clients';      -> 1
--   SHOW STATUS LIKE 'Rpl_semi_sync_source_status';       -> ON
