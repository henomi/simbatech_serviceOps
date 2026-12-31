CREATE TABLE IF NOT EXISTS teams (
    id UUID PRIMARY KEY,
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    specialty TEXT NOT NULL DEFAULT '',
    city TEXT NOT NULL DEFAULT '',
    lead_tech_id UUID NULL REFERENCES technician_profiles(id) ON DELETE SET NULL,
    lead_tech_name TEXT NOT NULL DEFAULT '',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (company_id, name)
);

CREATE TABLE IF NOT EXISTS team_members (
    team_id UUID NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    technician_id UUID NOT NULL REFERENCES technician_profiles(id) ON DELETE CASCADE,
    joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (team_id, technician_id)
);

CREATE INDEX IF NOT EXISTS idx_teams_company ON teams(company_id, is_active);
CREATE INDEX IF NOT EXISTS idx_team_members_company_tech ON team_members(company_id, technician_id);