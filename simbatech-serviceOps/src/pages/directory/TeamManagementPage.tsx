import React, {useState} from 'react';
import {Plus, Users} from 'lucide-react';
import {useAuth} from '../../context/AuthContext';
import {useAppData} from '../../context/AppDataContext';
import {useRouter} from '../../context/RouterContext';
import {Button, Card, Modal} from '../../components/ui/Primitives';

export const TeamManagementPage: React.FC = () => {
  const {hasPermission} = useAuth();
  const {teams, technicians, createTeam} = useAppData();
  const {navigate} = useRouter();

  const [createOpen, setCreateOpen] = useState(false);
  const [name, setName] = useState('');
  const [specialty, setSpecialty] = useState('');
  const [city, setCity] = useState('Addis Ababa');
  // const [leadTechId, setLeadTechId] = useState(technicians[0]?.id ?? '');

const [isSubmitting, setIsSubmitting] = useState(false);
const [error, setError] = useState<string | null>(null);
const [leadTechId, setLeadTechId] = useState('');

const handleCreate = async (e: React.FormEvent) => {
  e.preventDefault();
  setError(null);
  setIsSubmitting(true);
  try {
    const selectedLeadId = leadTechId;
    const lead = technicians.find((t) => t.id === selectedLeadId);
    await createTeam({
      name: name.trim(),
      specialty: specialty.trim(),
      city: city.trim(),
      leadTechId: selectedLeadId,
      leadTechName: lead?.name ?? 'Unassigned',
      memberIds: selectedLeadId ? [selectedLeadId] : [],
    });
    setCreateOpen(false);
    setName('');
    setSpecialty('');
    setLeadTechId('');
  } catch (err) {
    setError(err instanceof Error ? err.message : 'Unable to create team.');
  } finally {
    setIsSubmitting(false);
  }
};

  return (
    <div className="p-4 lg:p-6 flex flex-col gap-5">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="font-headline text-headline-lg text-on-surface">Team Management & Workload</h1>
          <p className="text-body-md text-on-surface-muted">
            Organize regional field service crews by technical specialty and monitor active dispatch capacity.
          </p>
        </div>
        {hasPermission('teams', 'create') ? (
          <Button variant="primary" onClick={() => setCreateOpen(true)}>
            <Plus className="w-4 h-4" />
            Create Team
          </Button>
        ) : null}
      </div>

      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        {teams.map((team) => {
          const members = technicians.filter((t) => team.memberIds.includes(t.id));
          return (
            <Card key={team.id} className="p-5 flex flex-col gap-4">
              <div className="flex items-start justify-between gap-2">
                <div>
                  <span className="font-mono text-mono-sm text-secondary">{team.id}</span>
                  <h2 className="font-title text-title-md text-on-surface mt-0.5">{team.name}</h2>
                  <p className="text-body-sm text-on-surface-muted">{team.specialty}</p>
                </div>
                <span className="px-2 py-0.5 rounded-xs bg-surface-subtle text-label-sm text-on-surface">
                  {team.city}
                </span>
              </div>

              <div>
                <div className="flex items-center justify-between text-label-md text-on-surface mb-1.5">
                  <span>Workload Capacity</span>
                  <span className="font-mono text-mono-sm tabular-nums">{team.capacityPct}%</span>
                </div>
                <div className="h-2 rounded-full bg-surface-subtle overflow-hidden">
                  <div
                    className={`h-full rounded-full ${
                      team.capacityPct > 80 ? 'bg-warning' : 'bg-secondary'
                    }`}
                    style={{width: `${team.capacityPct}%`}}
                  />
                </div>
              </div>

              <div className="pt-3 border-t border-outline flex flex-col gap-2">
                <p className="text-label-sm text-on-surface-muted">
                  Lead: <span className="text-on-surface">{team.leadTechName}</span> · {team.activeWorkOrders} active WOs
                </p>
                <div className="flex flex-wrap gap-1.5">
                  {members.map((m) => (
                    <button
                      key={m.id}
                      type="button"
                      onClick={() => navigate(`/technicians/${m.id}`)}
                      className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-sm bg-surface border border-outline hover:border-secondary text-body-sm text-on-surface"
                    >
                      <Users className="w-3.5 h-3.5 text-secondary" />
                      {m.name}
                    </button>
                  ))}
                </div>
              </div>
            </Card>
          );
        })}
      </div>

      <Modal open={createOpen} onClose={() => setCreateOpen(false)} title="Create Field Service Team">
        <form id="create-team-form" onSubmit={handleCreate} className="flex flex-col gap-4">
          {error ? (
            <p className="text-body-sm text-danger bg-danger/10 border border-danger/30 rounded-sm px-3 py-2">
              {error}
            </p>
          ) : null}
          <label className="flex flex-col gap-1.5">
            <span className="text-label-md text-on-surface">Team Name *</span>
            <input
              type="text"
              required
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="e.g. Hawassa Solar & UPS Crew"
              className="px-3 py-2 rounded-sm bg-surface border border-outline-strong text-body-md text-on-surface"
            />
          </label>
          <label className="flex flex-col gap-1.5">
            <span className="text-label-md text-on-surface">Specialty *</span>
            <input
              type="text"
              required
              value={specialty}
              onChange={(e) => setSpecialty(e.target.value)}
              className="px-3 py-2 rounded-sm bg-surface border border-outline-strong text-body-md text-on-surface"
            />
          </label>
          <label className="flex flex-col gap-1.5">
            <span className="text-label-md text-on-surface">City *</span>
            <input
              type="text"
              required
              value={city}
              onChange={(e) => setCity(e.target.value)}
              className="px-3 py-2 rounded-sm bg-surface border border-outline-strong text-body-md text-on-surface"
            />
          </label>
          <label className="flex flex-col gap-1.5">
            <span className="text-label-md text-on-surface">Team Lead Technician</span>
            <select
              value={leadTechId}
              onChange={(e) => setLeadTechId(e.target.value)}
              className="px-3 py-2 rounded-sm bg-surface border border-outline-strong text-body-md text-on-surface"
            >
              <option value="">Unassigned</option>
              {technicians.map((t) => (
                <option key={t.id} value={t.id}>
                  {t.name}
                </option>
              ))}
            </select>
          </label>
        </form>
        <div className="mt-5 pt-4 border-t border-outline flex justify-end gap-2">
          <Button variant="secondary" onClick={() => setCreateOpen(false)}>
            Cancel
          </Button>
          <Button type="submit" form="create-team-form" variant="primary" disabled={isSubmitting}>
           {isSubmitting ? 'Saving...' : 'Save Team'}
          </Button>
        </div>
      </Modal>
    </div>
  );
};

export default TeamManagementPage;
