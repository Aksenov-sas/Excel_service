import React, { useState, useEffect } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import ApiClient from '../../utils/api';
import '../../styles/components.css';

const TableEditor = () => {
    const { tableName } = useParams();
    const navigate = useNavigate();
    const [tableData, setTableData] = useState(null);
    const [loading, setLoading] = useState(true);
    const [editingRowId, setEditingRowId] = useState(null);
    const [editingRowData, setEditingRowData] = useState({});
    const [addingRow, setAddingRow] = useState(false);
    const [newRowData, setNewRowData] = useState({});
    const [currentPage, setCurrentPage] = useState(1);
    const [totalPages, setTotalPages] = useState(1);
    const [allTables, setAllTables] = useState([]);
    const [selectedTable, setSelectedTable] = useState(tableName || '');
    const itemsPerPage = 20; // Показывать больше строк на полном экране

    useEffect(() => {
        // Загрузить список всех таблиц
        loadAllTables();
        
        if (tableName) {
            setSelectedTable(tableName);
            loadTableData(currentPage);
        }
    }, [tableName, currentPage]);

    const loadAllTables = async () => {
        try {
            const response = await ApiClient.getTables();
            setAllTables(response.tables || []);
        } catch (error) {
            console.error('Failed to load tables:', error);
        }
    };

    const loadTableData = async (page) => {
        if (!selectedTable) {
            setLoading(false);
            return;
        }
        
        try {
            const data = await ApiClient.getTableData(selectedTable, page, itemsPerPage);
            setTableData(data);
            if (data.pagination) {
                setTotalPages(data.pagination.total_pages);
            }
        } catch (error) {
            console.error('Failed to load table data:', error);
        } finally {
            setLoading(false);
        }
    };

    const handleSaveRow = async (rowId, updatedData) => {
        if (!selectedTable) {
            alert('Пожалуйста, сначала выберите таблицу');
            return;
        }
        
        try {
            await ApiClient.updateTableRow(selectedTable, rowId, updatedData);
            // Обновляем данные в состоянии
            setTableData(prev => ({
                ...prev,
                data: prev.data.map(row => 
                    row.id === rowId ? { ...row, row_data: updatedData } : row
                )
            }));
            setEditingRowId(null);
            setEditingRowData({});
            alert('Строка успешно обновлена!');
        } catch (error) {
            console.error('Не удалось сохранить строку:', error);
            alert('Не удалось сохранить строку: ' + error.message);
        }
    };

    const handleAddRow = async () => {
        if (!selectedTable) {
            alert('Пожалуйста, сначала выберите таблицу');
            return;
        }
        
        try {
            await ApiClient.addTableRow(selectedTable, newRowData);
            // Обновляем данные на текущей странице
            loadTableData(currentPage);
            setAddingRow(false);
            setNewRowData({});
            alert('Строка успешно добавлена!');
        } catch (error) {
            console.error('Не удалось добавить строку:', error);
            alert('Не удалось добавить строку: ' + error.message);
        }
    };

    const handleDeleteRow = async (rowId) => {
        if (!selectedTable) {
            alert('Пожалуйста, сначала выберите таблицу');
            return;
        }
        
        if (window.confirm('Вы уверены, что хотите удалить эту строку?')) {
            try {
                await ApiClient.deleteTableRow(selectedTable, rowId);
                // Обновляем данные
                setTableData(prev => ({
                    ...prev,
                    data: prev.data.filter(row => row.id !== rowId)
                }));
                alert('Строка успешно удалена!');
            } catch (error) {
                console.error('Не удалось удалить строку:', error);
                alert('Не удалось удалить строку: ' + error.message);
            }
        }
    };

    const handleBack = () => {
        setSelectedTable('');
        if (tableName) {
            navigate('/table-editor');
        } else {
            navigate('/excel-processor');
        }
    };

    if (!selectedTable) {
        // Показать список таблиц для выбора
        return (
            <div className="full-table-editor">
                <header className="editor-header">
                    <div className="header-content">
                        <button className="btn-secondary" onClick={handleBack}>
                            ← Back to Excel Processor
                        </button>
                        <h1>Select Table to Edit</h1>
                    </div>
                </header>
                
                <div className="table-selection">
                    <h3>Доступные таблицы</h3>
                    {allTables.length > 0 ? (
                        <div className="tables-grid">
                            {allTables.map(table => (
                                <div 
                                    key={table.table_name} 
                                    className="table-card"
                                    onClick={() => {
                                        setSelectedTable(table.table_name);
                                        navigate(`/table-editor/${table.table_name}`);
                                    }}
                                >
                                    <h4>{table.original_name || table.table_name}</h4>
                                    <p>{table.row_count} строк, {table.column_count} колонок</p>
                                    <small>Создано: {new Date(table.created_at).toLocaleDateString()}</small>
                                </div>
                            ))}
                        </div>
                    ) : (
                        <p>Нет доступных таблиц. Загрузите файлы в разделе "Обработчик Excel".</p>
                    )}
                </div>
            </div>
        );
    }

    if (loading) {
        return (
            <div className="full-table-editor">
                <header className="editor-header">
                    <div className="header-content">
                        <button className="btn-secondary" onClick={handleBack}>
                            ← Back to Excel Processor
                        </button>
                        <h1>Editing: {selectedTable}</h1>
                    </div>
                </header>
                <div className="loading">Loading table data...</div>
            </div>
        );
    }

    if (!tableData) {
        return (
            <div className="full-table-editor">
                <header className="editor-header">
                    <div className="header-content">
                        <button className="btn-secondary" onClick={handleBack}>
                            ← Back to Excel Processor
                        </button>
                        <h1>Editing: {selectedTable}</h1>
                    </div>
                </header>
                <div className="error">Failed to load table data</div>
            </div>
        );
    }

    return (
        <div className="full-table-editor">
            <header className="editor-header">
                <div className="header-content">
                    <button className="btn-secondary" onClick={handleBack}>
                        ← Назад к обработчику Excel
                    </button>
                    <h1>Редактирование: {selectedTable}</h1>
                </div>
                <div className="editor-controls">
                    <button 
                        className={`btn-primary ${addingRow ? 'active' : ''}`}
                        onClick={() => setAddingRow(!addingRow)}
                    >
                        {addingRow ? 'Отмена' : 'Добавить строку'}
                    </button>
                </div>
            </header>

            {addingRow && (
                <div className="add-row-form full-width">
                    <h3>Добавить новую строку</h3>
                    {tableData.data.length > 0 && (() => {
                        let sampleRow = {};
                        const firstRow = tableData.data[0];
                        if (typeof firstRow.row_data === 'string') {
                            try {
                                sampleRow = JSON.parse(firstRow.row_data);
                            } catch (e) {
                                console.error('Error parsing first row data:', e);
                                sampleRow = { raw_data: 'Raw Data' };
                            }
                        } else {
                            sampleRow = firstRow.row_data || {};
                        }
                        
                        return Object.keys(sampleRow).map(key => (
                            <div key={key} className="form-group-inline">
                                <label>{key}</label>
                                <input
                                    type="text"
                                    value={newRowData[key] || ''}
                                    onChange={(e) => setNewRowData(prev => ({ ...prev, [key]: e.target.value }))}
                                    placeholder={key}
                                />
                            </div>
                        ));
                    })()}
                    <div className="form-actions">
                        <button className="btn-primary" onClick={handleAddRow}>Сохранить</button>
                        <button 
                            className="btn-secondary" 
                            onClick={() => {
                                setAddingRow(false);
                                setNewRowData({});
                            }}
                        >
                            Отмена
                        </button>
                    </div>
                </div>
            )}

            <div className="table-container full-screen">
                <table className="data-table full-width">
                    <thead>
                        <tr>
                            <th>ID</th>
                            {tableData.data.length > 0 && 
                                (() => {
                                    let headers = {};
                                    const firstRow = tableData.data[0];
                                    if (typeof firstRow.row_data === 'string') {
                                        try {
                                            headers = JSON.parse(firstRow.row_data);
                                        } catch (e) {
                                            console.error('Error parsing first row data for headers:', e);
                                            headers = { raw_data: 'Raw Data' };
                                        }
                                    } else {
                                        headers = firstRow.row_data || {};
                                    }
                                    return Object.keys(headers).map(key => <th key={key}>{key}</th>);
                                })()
                            }
                            <th>Действия</th>
                        </tr>
                    </thead>
                    <tbody>
                        {tableData.data.map((row, index) => {
                            let rowData = {};
                            if (typeof row.row_data === 'string') {
                                try {
                                    rowData = JSON.parse(row.row_data);
                                } catch (e) {
                                    console.error('Error parsing row_data:', e);
                                    rowData = { raw_data: row.row_data };
                                }
                            } else {
                                rowData = row.row_data || {};
                            }
                            
                            const isEditing = editingRowId === (row.id || index);
                            
                            return (
                                <tr key={row.id || index}>
                                    <td>{row.id}</td>
                                    {Object.entries(rowData).map(([key, value], i) => (
                                        isEditing ? (
                                            <td key={i}>
                                                <input
                                                    type="text"
                                                    value={editingRowData[key] || value || ''}
                                                    onChange={(e) => {
                                                        setEditingRowData(prev => ({
                                                            ...prev,
                                                            [key]: e.target.value
                                                        }));
                                                    }}
                                                />
                                            </td>
                                        ) : (
                                            <td key={i}>{value}</td>
                                        )
                                    ))}
                                    <td className="table-actions">
                                        {isEditing ? (
                                            <>
                                                <button 
                                                    className="action-btn small" 
                                                    onClick={() => handleSaveRow(row.id, editingRowData)}
                                                >
                                                    Сохранить
                                                </button>
                                                <button 
                                                    className="action-btn small" 
                                                    onClick={() => {
                                                        setEditingRowId(null);
                                                        setEditingRowData({});
                                                    }}
                                                >
                                                    Отмена
                                                </button>
                                            </>
                                        ) : (
                                            <>
                                                <button 
                                                    className="action-btn small" 
                                                    onClick={() => {
                                                        setEditingRowId(row.id || index);
                                                        setEditingRowData(rowData);
                                                    }}
                                                >
                                                    Редактировать
                                                </button>
                                                <button 
                                                    className="action-btn small" 
                                                    onClick={() => handleDeleteRow(row.id)}
                                                >
                                                    Удалить
                                                </button>
                                            </>
                                        )}
                                    </td>
                                </tr>
                            );
                        })}
                    </tbody>
                </table>
            </div>

            {/* Пагинация */}
            {totalPages > 1 && (
                <div className="pagination-controls">
                    <button 
                        className="btn-secondary" 
                        onClick={() => setCurrentPage(prev => Math.max(prev - 1, 1))}
                        disabled={currentPage === 1}
                    >
                        Previous
                    </button>
                    <span className="page-info">
                        Page {currentPage} of {totalPages}
                    </span>
                    <button 
                        className="btn-secondary" 
                        onClick={() => setCurrentPage(prev => Math.min(prev + 1, totalPages))}
                        disabled={currentPage === totalPages}
                    >
                        Next
                    </button>
                </div>
            )}
        </div>
    );
};

export default TableEditor;