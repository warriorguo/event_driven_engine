import { useState, useEffect } from 'react';
import { Button } from '../components/common';
import { EventTimeline, EventDetail, CreateEventModal } from '../components/events';
import { useEventStore } from '../store/eventStore';
import { useProcessorStore } from '../store/processorStore';
import type { EventStatus } from '../types';

export function ProcessingPage() {
  const [showCreateModal, setShowCreateModal] = useState(false);
  const [statusFilter, setStatusFilter] = useState<EventStatus | undefined>();
  const { selectedEvent, selectedEventLogs, fetchEvents } = useEventStore();
  const { processors, fetchProcessors } = useProcessorStore();

  useEffect(() => {
    fetchProcessors();
  }, [fetchProcessors]);

  const statusFilters: { label: string; value: EventStatus | undefined }[] = [
    { label: 'All', value: undefined },
    { label: 'New', value: 'NEW' },
    { label: 'Classified', value: 'CLASSIFIED' },
    { label: 'Processing', value: 'PROCESSING' },
    { label: 'Waiting', value: 'WAITING' },
    { label: 'Processed', value: 'PROCESSED' },
    { label: 'Reopened', value: 'REOPENED' },
  ];

  const handleFilterChange = (value: EventStatus | undefined) => {
    setStatusFilter(value);
    fetchEvents(value ? { status: value } : undefined);
  };

  return (
    <div className="h-screen flex flex-col">
      {/* Header */}
      <header className="bg-white border-b px-6 py-4">
        <div className="flex items-center justify-between">
          <h1 className="text-xl font-semibold text-gray-900">Event Processing</h1>
          <Button onClick={() => setShowCreateModal(true)}>New Event</Button>
        </div>

        {/* Filter tabs */}
        <div className="mt-4 flex gap-2">
          {statusFilters.map(filter => (
            <button
              key={filter.label}
              onClick={() => handleFilterChange(filter.value)}
              className={`px-3 py-1.5 text-sm font-medium rounded-md transition-colors ${
                statusFilter === filter.value
                  ? 'bg-blue-100 text-blue-700'
                  : 'text-gray-600 hover:bg-gray-100'
              }`}
            >
              {filter.label}
            </button>
          ))}
        </div>
      </header>

      {/* Main content */}
      <div className="flex-1 flex overflow-hidden">
        {/* Event list */}
        <div className="w-96 border-r bg-gray-50 overflow-y-auto p-4">
          <EventTimeline statusFilter={statusFilter} />
        </div>

        {/* Event detail */}
        <div className="flex-1 overflow-y-auto p-6">
          {selectedEvent ? (
            <EventDetail
              event={selectedEvent}
              logs={selectedEventLogs}
              processors={processors}
            />
          ) : (
            <div className="flex items-center justify-center h-full text-gray-500">
              Select an event to view details
            </div>
          )}
        </div>
      </div>

      {/* Create modal */}
      <CreateEventModal
        isOpen={showCreateModal}
        onClose={() => setShowCreateModal(false)}
      />
    </div>
  );
}
