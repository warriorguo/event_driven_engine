import { useEffect } from 'react';
import { EventCard } from './EventCard';
import { useEventStore } from '../../store/eventStore';
import type { EventStatus } from '../../types';

interface EventTimelineProps {
  statusFilter?: EventStatus;
}

export function EventTimeline({ statusFilter }: EventTimelineProps) {
  const { events, selectedEvent, loading, fetchEvents, selectEvent } = useEventStore();

  useEffect(() => {
    fetchEvents(statusFilter ? { status: statusFilter } : undefined);
  }, [fetchEvents, statusFilter]);

  if (loading && events.length === 0) {
    return (
      <div className="flex items-center justify-center h-40">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
      </div>
    );
  }

  if (events.length === 0) {
    return (
      <div className="text-center py-8 text-gray-500">
        No events found
      </div>
    );
  }

  return (
    <div className="space-y-3">
      {events.map(event => (
        <EventCard
          key={event.id}
          event={event}
          selected={selectedEvent?.id === event.id}
          onClick={() => selectEvent(event)}
        />
      ))}
    </div>
  );
}
