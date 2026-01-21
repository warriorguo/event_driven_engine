import axios, { AxiosError } from 'axios';
import type {
  Event,
  EventListResponse,
  CreateEventRequest,
  UpdateEventRequest,
  EventLog,
  Processor,
  CreateProcessorRequest,
  UpdateProcessorRequest,
  ClassifierSpec,
  LLMSettings,
  LLMSettingsRequest,
  TestLLMResponse,
  ClassificationResult,
  ProcessingResult,
} from '../types';

const api = axios.create({
  baseURL: '/api/v1',
  headers: {
    'Content-Type': 'application/json',
  },
});

// Error handling helper
const handleError = (error: unknown): never => {
  if (error instanceof AxiosError && error.response?.data?.message) {
    throw new Error(error.response.data.message);
  }
  throw error;
};

// Events API
export const eventsApi = {
  list: async (params?: {
    status?: string;
    processor?: string;
    priority?: number;
  }): Promise<EventListResponse> => {
    try {
      const response = await api.get<EventListResponse>('/events', { params });
      return response.data;
    } catch (error) {
      return handleError(error);
    }
  },

  get: async (id: string): Promise<Event> => {
    try {
      const response = await api.get<Event>(`/events/${id}`);
      return response.data;
    } catch (error) {
      return handleError(error);
    }
  },

  create: async (data: CreateEventRequest): Promise<Event> => {
    try {
      const response = await api.post<Event>('/events', data);
      return response.data;
    } catch (error) {
      return handleError(error);
    }
  },

  update: async (id: string, data: UpdateEventRequest): Promise<Event> => {
    try {
      const response = await api.put<Event>(`/events/${id}`, data);
      return response.data;
    } catch (error) {
      return handleError(error);
    }
  },

  delete: async (id: string): Promise<void> => {
    try {
      await api.delete(`/events/${id}`);
    } catch (error) {
      return handleError(error);
    }
  },

  getLogs: async (id: string): Promise<EventLog[]> => {
    try {
      const response = await api.get<EventLog[]>(`/events/${id}/logs`);
      return response.data;
    } catch (error) {
      return handleError(error);
    }
  },

  classify: async (id: string): Promise<ClassificationResult> => {
    try {
      const response = await api.post<ClassificationResult>(`/events/${id}/classify`);
      return response.data;
    } catch (error) {
      return handleError(error);
    }
  },

  confirmProcessor: async (id: string, processorName: string): Promise<Event> => {
    try {
      const response = await api.post<Event>(`/events/${id}/confirm-processor`, {
        processor_name: processorName,
      });
      return response.data;
    } catch (error) {
      return handleError(error);
    }
  },

  assignProcessor: async (id: string, processorName: string): Promise<Event> => {
    try {
      const response = await api.post<Event>(`/events/${id}/assign-processor`, {
        processor_name: processorName,
      });
      return response.data;
    } catch (error) {
      return handleError(error);
    }
  },

  process: async (id: string): Promise<ProcessingResult> => {
    try {
      const response = await api.post<ProcessingResult>(`/events/${id}/process`);
      return response.data;
    } catch (error) {
      return handleError(error);
    }
  },

  complete: async (id: string): Promise<Event> => {
    try {
      const response = await api.post<Event>(`/events/${id}/complete`);
      return response.data;
    } catch (error) {
      return handleError(error);
    }
  },

  reopen: async (id: string): Promise<Event> => {
    try {
      const response = await api.post<Event>(`/events/${id}/reopen`);
      return response.data;
    } catch (error) {
      return handleError(error);
    }
  },
};

// Processors API
export const processorsApi = {
  list: async (enabledOnly = false): Promise<Processor[]> => {
    try {
      const response = await api.get<Processor[]>('/processors', {
        params: { enabled_only: enabledOnly },
      });
      return response.data;
    } catch (error) {
      return handleError(error);
    }
  },

  get: async (name: string): Promise<Processor> => {
    try {
      const response = await api.get<Processor>(`/processors/${name}`);
      return response.data;
    } catch (error) {
      return handleError(error);
    }
  },

  create: async (data: CreateProcessorRequest): Promise<Processor> => {
    try {
      const response = await api.post<Processor>('/processors', data);
      return response.data;
    } catch (error) {
      return handleError(error);
    }
  },

  update: async (name: string, data: UpdateProcessorRequest): Promise<Processor> => {
    try {
      const response = await api.put<Processor>(`/processors/${name}`, data);
      return response.data;
    } catch (error) {
      return handleError(error);
    }
  },

  delete: async (name: string): Promise<void> => {
    try {
      await api.delete(`/processors/${name}`);
    } catch (error) {
      return handleError(error);
    }
  },

  toggle: async (name: string): Promise<Processor> => {
    try {
      const response = await api.post<Processor>(`/processors/${name}/toggle`);
      return response.data;
    } catch (error) {
      return handleError(error);
    }
  },
};

// Settings API
export const settingsApi = {
  getClassifierSpec: async (): Promise<ClassifierSpec> => {
    try {
      const response = await api.get<ClassifierSpec>('/settings/classifier-spec');
      return response.data;
    } catch (error) {
      return handleError(error);
    }
  },

  updateClassifierSpec: async (spec: string): Promise<ClassifierSpec> => {
    try {
      const response = await api.put<ClassifierSpec>('/settings/classifier-spec', { spec });
      return response.data;
    } catch (error) {
      return handleError(error);
    }
  },

  getLLMSettings: async (): Promise<LLMSettings> => {
    try {
      const response = await api.get<LLMSettings>('/settings/llm');
      return response.data;
    } catch (error) {
      return handleError(error);
    }
  },

  updateLLMSettings: async (data: LLMSettingsRequest): Promise<LLMSettings> => {
    try {
      const response = await api.put<LLMSettings>('/settings/llm', data);
      return response.data;
    } catch (error) {
      return handleError(error);
    }
  },

  testLLM: async (): Promise<TestLLMResponse> => {
    try {
      const response = await api.post<TestLLMResponse>('/settings/llm/test');
      return response.data;
    } catch (error) {
      return handleError(error);
    }
  },
};
