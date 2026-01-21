import { format } from 'date-fns';
import { Card, StatusBadge, PriorityBadge } from '../common';
import type { Event } from '../../types';

interface EventCardProps {
  event: Event;
  selected?: boolean;
  onClick?: () => void;
}

export function EventCard({ event, selected, onClick }: EventCardProps) {
  return (
    <Card
      className="hover:border-blue-300"
      selected={selected}
      onClick={onClick}
    >
      <div className="flex items-start justify-between">
        <div className="flex-1 min-w-0">
          <h3 className="text-sm font-medium text-gray-900 truncate">
            {event.title}
          </h3>
          <p className="mt-1 text-xs text-gray-500 line-clamp-2">
            {event.content_md.substring(0, 100)}...
          </p>
        </div>
      </div>

      <div className="mt-3 flex items-center gap-2 flex-wrap">
        <StatusBadge status={event.status} />
        <PriorityBadge priority={event.priority} />
        {event.current_processor && (
          <span className="text-xs text-gray-500">
            {event.current_processor}
          </span>
        )}
      </div>

      <div className="mt-2 text-xs text-gray-400">
        {format(new Date(event.created_at), 'MMM d, yyyy h:mm a')}
      </div>
    </Card>
  );
}
