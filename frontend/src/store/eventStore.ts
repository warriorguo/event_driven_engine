import { create } from 'zustand';
import type { Event, EventLog, CreateEventRequest, ClassificationResult, ProcessingResult } from '../types';
import { eventsApi } from '../api/client';

interface EventState {
  events: Event[];
  selectedEvent: Event | null;
  selectedEventLogs: EventLog[];
  loading: boolean;
  error: string | null;

  // Actions
  fetchEvents: (params?: { status?: string; processor?: string; priority?: number }) => Promise<void>;
  fetchEvent: (id: string) => Promise<void>;
  fetchEventLogs: (id: string) => Promise<void>;
  createEvent: (data: CreateEventRequest) => Promise<Event>;
  deleteEvent: (id: string) => Promise<void>;
  classifyEvent: (id: string) => Promise<ClassificationResult>;
  confirmProcessor: (id: string, processorName: string) => Promise<void>;
  assignProcessor: (id: string, processorName: string) => Promise<void>;
  processEvent: (id: string) => Promise<ProcessingResult>;
  completeEvent: (id: string) => Promise<void>;
  reopenEvent: (id: string) => Promise<void>;
  selectEvent: (event: Event | null) => void;
  clearError: () => void;
}

export const useEventStore = create<EventState>((set, get) => ({
  events: [],
  selectedEvent: null,
  selectedEventLogs: [],
  loading: false,
  error: null,

  fetchEvents: async (params) => {
    set({ loading: true, error: null });
    try {
      const response = await eventsApi.list(params);
      set({ events: response.events, loading: false });
    } catch (error) {
      set({ error: (error as Error).message, loading: false });
    }
  },

  fetchEvent: async (id: string) => {
    set({ loading: true, error: null });
    try {
      const event = await eventsApi.get(id);
      set({ selectedEvent: event, loading: false });
      // Also update in the events list
      const events = get().events.map(e => e.id === id ? event : e);
      set({ events });
    } catch (error) {
      set({ error: (error as Error).message, loading: false });
    }
  },

  fetchEventLogs: async (id: string) => {
    try {
      const logs = await eventsApi.getLogs(id);
      set({ selectedEventLogs: logs });
    } catch (error) {
      set({ error: (error as Error).message });
    }
  },

  createEvent: async (data: CreateEventRequest) => {
    set({ loading: true, error: null });
    try {
      const event = await eventsApi.create(data);
      set({ events: [event, ...get().events], loading: false });
      return event;
    } catch (error) {
      set({ error: (error as Error).message, loading: false });
      throw error;
    }
  },

  deleteEvent: async (id: string) => {
    set({ loading: true, error: null });
    try {
      await eventsApi.delete(id);
      set({
        events: get().events.filter(e => e.id !== id),
        selectedEvent: get().selectedEvent?.id === id ? null : get().selectedEvent,
        loading: false,
      });
    } catch (error) {
      set({ error: (error as Error).message, loading: false });
      throw error;
    }
  },

  classifyEvent: async (id: string) => {
    set({ loading: true, error: null });
    try {
      const result = await eventsApi.classify(id);
      // Refresh the event
      await get().fetchEvent(id);
      await get().fetchEventLogs(id);
      set({ loading: false });
      return result;
    } catch (error) {
      set({ error: (error as Error).message, loading: false });
      throw error;
    }
  },

  confirmProcessor: async (id: string, processorName: string) => {
    set({ loading: true, error: null });
    try {
      const event = await eventsApi.confirmProcessor(id, processorName);
      set({
        selectedEvent: event,
        events: get().events.map(e => e.id === id ? event : e),
        loading: false,
      });
      await get().fetchEventLogs(id);
    } catch (error) {
      set({ error: (error as Error).message, loading: false });
      throw error;
    }
  },

  assignProcessor: async (id: string, processorName: string) => {
    set({ loading: true, error: null });
    try {
      const event = await eventsApi.assignProcessor(id, processorName);
      set({
        selectedEvent: event,
        events: get().events.map(e => e.id === id ? event : e),
        loading: false,
      });
      await get().fetchEventLogs(id);
    } catch (error) {
      set({ error: (error as Error).message, loading: false });
      throw error;
    }
  },

  processEvent: async (id: string) => {
    set({ loading: true, error: null });
    try {
      const result = await eventsApi.process(id);
      // Refresh the event
      await get().fetchEvent(id);
      await get().fetchEventLogs(id);
      set({ loading: false });
      return result;
    } catch (error) {
      set({ error: (error as Error).message, loading: false });
      throw error;
    }
  },

  completeEvent: async (id: string) => {
    set({ loading: true, error: null });
    try {
      const event = await eventsApi.complete(id);
      set({
        selectedEvent: event,
        events: get().events.map(e => e.id === id ? event : e),
        loading: false,
      });
      await get().fetchEventLogs(id);
    } catch (error) {
      set({ error: (error as Error).message, loading: false });
      throw error;
    }
  },

  reopenEvent: async (id: string) => {
    set({ loading: true, error: null });
    try {
      const event = await eventsApi.reopen(id);
      set({
        selectedEvent: event,
        events: get().events.map(e => e.id === id ? event : e),
        loading: false,
      });
      await get().fetchEventLogs(id);
    } catch (error) {
      set({ error: (error as Error).message, loading: false });
      throw error;
    }
  },

  selectEvent: (event: Event | null) => {
    set({ selectedEvent: event, selectedEventLogs: [] });
    if (event) {
      get().fetchEventLogs(event.id);
    }
  },

  clearError: () => set({ error: null }),
}));
