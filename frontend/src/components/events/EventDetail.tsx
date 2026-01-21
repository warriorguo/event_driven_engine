import { format } from 'date-fns';
import { useState } from 'react';
import { Button, Card, StatusBadge, PriorityBadge, MarkdownViewer } from '../common';
import type { Event, EventLog, Processor } from '../../types';
import { useEventStore } from '../../store/eventStore';
import toast from 'react-hot-toast';

interface EventDetailProps {
  event: Event;
  logs: EventLog[];
  processors: Processor[];
}

export function EventDetail({ event, logs, processors }: EventDetailProps) {
  const [showProcessorSelect, setShowProcessorSelect] = useState(false);
  const {
    classifyEvent,
    confirmProcessor,
    assignProcessor,
    processEvent,
    completeEvent,
    reopenEvent,
    deleteEvent,
    loading,
  } = useEventStore();

  const handleClassify = async () => {
    try {
      const result = await classifyEvent(event.id);
      if (result.auto_selected_name) {
        toast.success(`Auto-assigned to ${result.auto_selected_name}`);
      } else if (result.requires_confirmation) {
        toast.success('Classification complete - please select a processor');
      }
    } catch {
      toast.error('Classification failed');
    }
  };

  const handleConfirmProcessor = async (name: string) => {
    try {
      await confirmProcessor(event.id, name);
      toast.success(`Processor ${name} confirmed`);
    } catch {
      toast.error('Failed to confirm processor');
    }
  };

  const handleAssignProcessor = async (name: string) => {
    try {
      await assignProcessor(event.id, name);
      setShowProcessorSelect(false);
      toast.success(`Processor ${name} assigned`);
    } catch {
      toast.error('Failed to assign processor');
    }
  };

  const handleProcess = async () => {
    try {
      const result = await processEvent(event.id);
      if (result.needs_action) {
        toast.success('Processing paused - action required');
      } else {
        toast.success('Processing complete');
      }
    } catch {
      toast.error('Processing failed');
    }
  };

  const handleComplete = async () => {
    try {
      await completeEvent(event.id);
      toast.success('Event marked as complete');
    } catch {
      toast.error('Failed to complete event');
    }
  };

  const handleReopen = async () => {
    try {
      await reopenEvent(event.id);
      toast.success('Event reopened');
    } catch {
      toast.error('Failed to reopen event');
    }
  };

  const handleDelete = async () => {
    if (!confirm('Are you sure you want to delete this event?')) return;
    try {
      await deleteEvent(event.id);
      toast.success('Event deleted');
    } catch {
      toast.error('Failed to delete event');
    }
  };

  const getAvailableActions = () => {
    const actions: React.ReactNode[] = [];

    switch (event.status) {
      case 'NEW':
        actions.push(
          <Button key="classify" onClick={handleClassify} loading={loading}>
            Classify
          </Button>
        );
        break;
      case 'CLASSIFIED':
        if (event.candidate_processors.length > 0 && !event.current_processor) {
          // Show candidate selection
        } else if (event.current_processor) {
          actions.push(
            <Button key="process" onClick={handleProcess} loading={loading}>
              Process
            </Button>
          );
        }
        break;
      case 'PROCESSING':
      case 'WAITING':
        actions.push(
          <Button key="complete" onClick={handleComplete} loading={loading}>
            Mark Complete
          </Button>
        );
        break;
      case 'PROCESSED':
        actions.push(
          <Button key="reopen" variant="secondary" onClick={handleReopen} loading={loading}>
            Reopen
          </Button>
        );
        break;
      case 'REOPENED':
        actions.push(
          <Button key="classify" onClick={handleClassify} loading={loading}>
            Re-classify
          </Button>
        );
        if (event.current_processor) {
          actions.push(
            <Button key="process" onClick={handleProcess} loading={loading}>
              Process
            </Button>
          );
        }
        break;
    }

    return actions;
  };

  return (
    <div className="space-y-4">
      {/* Header */}
      <Card>
        <div className="flex items-start justify-between">
          <div>
            <h2 className="text-lg font-semibold text-gray-900">{event.title}</h2>
            <div className="mt-2 flex items-center gap-2">
              <StatusBadge status={event.status} />
              <PriorityBadge priority={event.priority} />
            </div>
          </div>
          <div className="flex gap-2">
            <Button variant="ghost" size="sm" onClick={() => setShowProcessorSelect(!showProcessorSelect)}>
              Assign
            </Button>
            <Button variant="danger" size="sm" onClick={handleDelete}>
              Delete
            </Button>
          </div>
        </div>

        {/* Processor selection */}
        {showProcessorSelect && (
          <div className="mt-4 p-3 bg-gray-50 rounded-md">
            <h4 className="text-sm font-medium mb-2">Assign Processor</h4>
            <div className="flex flex-wrap gap-2">
              {processors.filter(p => p.enabled).map(p => (
                <Button
                  key={p.name}
                  variant="secondary"
                  size="sm"
                  onClick={() => handleAssignProcessor(p.name)}
                >
                  {p.name}
                </Button>
              ))}
            </div>
          </div>
        )}

        {/* Current processor */}
        {event.current_processor && (
          <div className="mt-3 text-sm text-gray-600">
            Assigned to: <span className="font-medium">{event.current_processor}</span>
          </div>
        )}

        {/* Candidate processors */}
        {event.candidate_processors.length > 0 && !event.current_processor && (
          <div className="mt-4 p-3 bg-blue-50 rounded-md">
            <h4 className="text-sm font-medium text-blue-900 mb-2">Select a processor:</h4>
            <div className="space-y-2">
              {event.candidate_processors.map(candidate => (
                <div
                  key={candidate.name}
                  className="flex items-center justify-between p-2 bg-white rounded border"
                >
                  <div>
                    <span className="font-medium">{candidate.name}</span>
                    <span className="ml-2 text-sm text-gray-500">
                      ({Math.round(candidate.score * 100)}%)
                    </span>
                    <p className="text-xs text-gray-500">{candidate.reason}</p>
                  </div>
                  <Button size="sm" onClick={() => handleConfirmProcessor(candidate.name)}>
                    Select
                  </Button>
                </div>
              ))}
            </div>
          </div>
        )}

        {/* Actions */}
        <div className="mt-4 flex gap-2">
          {getAvailableActions()}
        </div>

        {/* Metadata */}
        <div className="mt-4 pt-3 border-t text-xs text-gray-500">
          <div>Created: {format(new Date(event.created_at), 'PPpp')}</div>
          <div>Updated: {format(new Date(event.updated_at), 'PPpp')}</div>
        </div>
      </Card>

      {/* Content */}
      <Card>
        <h3 className="text-sm font-medium text-gray-900 mb-2">Content</h3>
        <MarkdownViewer content={event.content_md} />
      </Card>

      {/* Logs */}
      <Card>
        <h3 className="text-sm font-medium text-gray-900 mb-3">Activity Log</h3>
        <div className="space-y-3">
          {logs.length === 0 ? (
            <p className="text-sm text-gray-500">No activity yet</p>
          ) : (
            logs.map(log => (
              <div key={log.id} className="border-l-2 border-gray-200 pl-3 py-1">
                <div className="flex items-center gap-2 text-xs text-gray-500">
                  <span className="font-medium">{log.source}</span>
                  <span>{format(new Date(log.timestamp), 'MMM d, h:mm a')}</span>
                </div>
                <MarkdownViewer content={log.message_md} className="mt-1" />
              </div>
            ))
          )}
        </div>
      </Card>
    </div>
  );
}
