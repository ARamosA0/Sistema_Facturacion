-- The Z close reads the registers of one day; without this it scans them all.
CREATE INDEX cash_sessions_business_day ON cash_sessions (organization_id, business_day_id);
