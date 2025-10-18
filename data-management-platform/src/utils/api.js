// API utility functions to connect frontend to backend
const API_BASE_URL = process.env.REACT_APP_API_URL || 'http://localhost:8080/api/v1';

class ApiClient {
  constructor() {
    this.baseURL = API_BASE_URL;
  }

  // Generic request method
  async request(endpoint, options = {}) {
    const url = `${this.baseURL}${endpoint}`;
    const config = {
      headers: {
        'Content-Type': 'application/json',
        ...options.headers,
      },
      ...options,
    };

    try {
      const response = await fetch(url, config);
      
      // Проверяем, есть ли тело ответа
      if (!response.body) {
        throw new Error('Пустое тело ответа');
      }

      // Получаем текст ответа для проверки
      const responseText = await response.text();
      
      // Проверяем, что текст ответа - это корректный JSON
      let data;
      try {
        data = JSON.parse(responseText);
      } catch (parseError) {
        console.error('Не удалось разобрать JSON-ответ:', responseText);
        throw new Error(`Некорректный JSON-ответ: ${parseError.message}`);
      }

      if (!response.ok) {
        throw new Error(data.message || `Ошибка HTTP! статус: ${response.status}`);
      }

      return data;
    } catch (error) {
      console.error(`Ошибка запроса API для ${url}:`, error);
      throw error;
    }
  }

  // File upload
  async uploadFile(file) {
    const formData = new FormData();
    formData.append('file', file);

    // Для FormData не используем JSON Content-Type
    const response = await fetch(`${this.baseURL}/upload`, {
      method: 'POST',
      body: formData,
      // Не устанавливаем Content-Type заголовок для FormData, браузер сделает это автоматически
    });

    // Проверяем статус ответа
    if (!response.ok) {
      const errorText = await response.text();
      let errorData;
      try {
        errorData = JSON.parse(errorText.trim());
        throw new Error(errorData.message || `Ошибка HTTP! статус: ${response.status}`);
      } catch (parseError) {
        console.error('Не удалось разобрать ответ об ошибке как JSON:', errorText);
        throw new Error(`Ошибка HTTP! статус: ${response.status}, ответ: ${errorText}`);
      }
    }

    // Для успешного ответа получаем текст
    const responseText = await response.text();
    
    // Удаляем потенциально проблемные символы и пробелы
    const cleanResponseText = responseText.trim();
    
    // Проверяем, что начинается с { или [
    if (!cleanResponseText.startsWith('{') && !cleanResponseText.startsWith('[')) {
      throw new Error(`Некорректный формат JSON-ответа: ${cleanResponseText.substring(0, 50)}...`);
    }
    
    // Ищем конец JSON объекта/массива
    let jsonEnd = -1;
    let braceCount = 0;
    let bracketCount = 0;
    let inString = false;
    let escapeNext = false;
    
    for (let i = 0; i < cleanResponseText.length; i++) {
      const char = cleanResponseText[i];
      
      if (escapeNext) {
        escapeNext = false;
        continue;
      }
      
      if (char === '\\') {
        escapeNext = true;
        continue;
      }
      
      if (char === '"' && !escapeNext) {
        inString = !inString;
        continue;
      }
      
      if (inString) continue;
      
      if (char === '{') {
        braceCount++;
      } else if (char === '}') {
        braceCount--;
        if (braceCount === 0 && bracketCount === 0) {
          jsonEnd = i + 1;
          break;
        }
      } else if (char === '[') {
        bracketCount++;
      } else if (char === ']') {
        bracketCount--;
        if (braceCount === 0 && bracketCount === 0) {
          jsonEnd = i + 1;
          break;
        }
      }
    }
    
    let jsonString = cleanResponseText;
    if (jsonEnd > 0) {
      jsonString = cleanResponseText.substring(0, jsonEnd);
    }
    
    let data;
    try {
      data = JSON.parse(jsonString);
    } catch (parseError) {
      console.error('Не удалось разобрать ответ загрузки как JSON:', jsonString);
      console.error('Полный текст ответа:', cleanResponseText);
      throw new Error(`Некорректный JSON в ответе загрузки: ${parseError.message}`);
    }

    return data;
  }

  // Получить список таблиц
  async getTables() {
    return this.request('/tables', {
      method: 'GET',
    });
  }

  // Получить данные таблицы
  async getTableData(tableName) {
    return this.request(`/tables/${tableName}/data`, {
      method: 'GET',
    });
  }

  // Запросить данные таблицы
  async queryTableData(tableName, query) {
    return this.request(`/tables/${tableName}/query`, {
      method: 'POST',
      body: JSON.stringify(query),
    });
  }

  // Version control operations
  
  // Commit changes
  async commitChanges(message) {
    return this.request('/version/commit', {
      method: 'POST',
      body: JSON.stringify({ message }),
    });
  }

  // Get version history
  async getVersionHistory() {
    return this.request('/version/history', {
      method: 'GET',
    });
  }

  // Rollback to a specific version
  async rollback(versionId) {
    return this.request('/version/rollback', {
      method: 'POST',
      body: JSON.stringify({ version_id: versionId }),
    });
  }

  // Sync tables
  async syncTables() {
    return this.request('/version/sync', {
      method: 'POST',
    });
  }

  // Get diff between versions
  async getDiff() {
    return this.request('/version/diff', {
      method: 'GET',
    });
  }

  // Get dashboard statistics
  async getDashboardStats() {
    return this.request('/dashboard/stats', {
      method: 'GET',
    });
  }
  
  // Delete a file/table (placeholder - not implemented in backend yet)
  async deleteFile(tableId) {
    return this.request(`/tables/${tableId}`, {
      method: 'DELETE',
    });
  }
  
  // Save material test
  async saveMaterialTest(testData) {
    return this.request('/material-tests', {
      method: 'POST',
      body: JSON.stringify(testData),
    });
  }
  
  // Get material tests
  async getMaterialTests() {
    return this.request('/material-tests', {
      method: 'GET',
    });
  }
  
  // Обновить строку таблицы
  async updateTableRow(tableName, rowId, rowData) {
    return this.request(`/tables/${tableName}/data/${rowId}`, {
      method: 'PUT',
      body: JSON.stringify({ row_data: rowData }),
    });
  }
  
  // Добавить строку в таблицу
  async addTableRow(tableName, rowData) {
    return this.request(`/tables/${tableName}/data`, {
      method: 'POST',
      body: JSON.stringify({ row_data: rowData }),
    });
  }
  
  // Удалить строку из таблицы
  async deleteTableRow(tableName, rowId) {
    return this.request(`/tables/${tableName}/data/${rowId}`, {
      method: 'DELETE',
    });
  }
}

export default new ApiClient();