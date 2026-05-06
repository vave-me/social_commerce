// Temporary stub for AssistantService until AI functionality is re-implemented
export class ConversationNotFoundError extends Error {
  constructor(message) {
    super(message);
    this.name = 'ConversationNotFoundError';
  }
}

export class AssistantNotFoundError extends Error {
  constructor(message) {
    super(message);
    this.name = 'AssistantNotFoundError';
  }
}

class AssistantServiceStub {
  async getAssistants() {
    return [];
  }

  async getConversations() {
    return [];
  }

  async getConversation(id) {
    throw new ConversationNotFoundError('Conversation not found');
  }

  async createConversation(data) {
    return { id: 'stub-conversation', ...data };
  }

  async deleteConversation(id) {
    return true;
  }

  async getMessages(conversationId) {
    return [];
  }

  async sendMessage(conversationId, message) {
    return { id: 'stub-message', content: message };
  }

  async getStats() {
    return { totalConversations: 0, totalMessages: 0 };
  }
}

export const getAssistantService = () => new AssistantServiceStub();