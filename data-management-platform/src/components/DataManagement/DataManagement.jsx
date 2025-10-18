import React, { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import ApiClient from '../../utils/api';
import '../../styles/components.css';

const DataManagement = () => {
    const [tables, setTables] = useState([]);
    const [loading, setLoading] = useState(true);
    const [selectedTable, setSelectedTable] = useState(null);
    const [tableData, setTableData] = useState(null);
    const [loadingTable, setLoadingTable] = useState(false);
    const navigate = useNavigate();

    useEffect(() => {
        loadTables();
    }, []);

    const loadTables = async () => {
        try {
            const response = await ApiClient.getTables();
            setTables(response.tables || []);
        } catch (error) {
            console.error('Failed to load tables:', error);
            setTables([]);
        } finally {
            setLoading(false);
        }
    };

    const loadTableData = async (tableName) => {
        setLoadingTable(true);
        try {
            const response = await ApiClient.getTableData(tableName);
            setTableData(response);
            setSelectedTable(tableName);
        } catch (error) {
            console.error('Failed to load table data:', error);
            setTableData(null);
        } finally {
            setLoadingTable(false);
        }
    };

    const handleViewTable = (tableName) => {
        loadTableData(tableName);
    };

    const handleEditTable = (tableName) => {
        // For now, navigate to the ExcelProcessor where the table can be viewed
        navigate(`/excel-processor`);
        // In a real implementation, would open an editor for the specific table
    };

    const handleExport = (tableName) => {
        alert(`Export functionality would export table: ${tableName}`);
    };

    // Function to format row data for display
    const formatRowData = (rowData) => {
        if (typeof rowData === 'string') {
            try {
                const parsed = JSON.parse(rowData);
                return Object.values(parsed).join(', ');
            } catch {
                return rowData;
            }
        } else if (typeof rowData === 'object') {
            return Object.values(rowData).join(', ');
        }
        return rowData;
    };

    return (
        <div className="page-content">
            <header className="page-header">
                <h1>Управление данными</h1>
                <p>Управление базами данных, таблицами и рабочими процессами</p>
            </header>

            <div className="data-management-grid">
                <div className="management-card">
                    <h3>📊 Available Tables</h3>
                    <div className="card-content">
                        {loading ? (
                            <p>Loading tables...</p>
                        ) : tables.length > 0 ? (
                            <div className="tables-list">
                                <table className="data-table">
                                    <thead>
                                        <tr>
                                            <th>Table Name</th>
                                            <th>Rows</th>
                                            <th>Columns</th>
                                            <th>Created</th>
                                            <th>Actions</th>
                                        </tr>
                                    </thead>
                                    <tbody>
                                        {tables.map((table) => (
                                            <tr key={table.id}>
                                                <td>{table.original_name || table.table_name}</td>
                                                <td>{table.row_count}</td>
                                                <td>{table.column_count}</td>
                                                <td>{new Date(table.created_at).toLocaleDateString()}</td>
                                                <td>
                                                    <button 
                                                        className="action-btn small" 
                                                        onClick={() => handleViewTable(table.table_name)}
                                                    >
                                                        View
                                                    </button>
                                                    <button 
                                                        className="action-btn small" 
                                                        onClick={() => handleEditTable(table.table_name)}
                                                    >
                                                        Edit
                                                    </button>
                                                    <button 
                                                        className="action-btn small" 
                                                        onClick={() => handleExport(table.table_name)}
                                                    >
                                                        Export
                                                    </button>
                                                </td>
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>
                            </div>
                        ) : (
                            <p>No tables available. Upload files in the Excel Processor section.</p>
                        )}
                    </div>
                </div>

                {selectedTable && (
                    <div className="management-card">
                        <h3>📥 Table Data: {selectedTable}</h3>
                        <div className="card-content">
                            {loadingTable ? (
                                <p>Loading table data...</p>
                            ) : tableData && tableData.data ? (
                                <div className="table-data-container">
                                    <table className="data-table">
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
                                                                console.error('Error parsing first row data for headers in DataManagement:', e);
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
                                            {tableData.data.slice(0, 10).map((row, index) => {
                                                let rowData = {};
                                                if (typeof row.row_data === 'string') {
                                                    try {
                                                        rowData = JSON.parse(row.row_data);
                                                    } catch (e) {
                                                        console.error('Error parsing row_data in DataManagement:', e);
                                                        rowData = { raw_data: row.row_data };
                                                    }
                                                } else {
                                                    rowData = row.row_data || {};
                                                }
                                                return (
                                                    <tr key={row.id || index}>
                                                        <td>{row.id}</td>
                                                        {Object.values(rowData).map((value, i) => (
                                                            <td key={i}>{value}</td>
                                                        ))}
                                                        <td className="table-actions">
                                                            <button 
                                                                className="action-btn small" 
                                                                onClick={() => {
                                                                    // Перенаправляем на полноэкранный редактор таблиц
                                                                    navigate(`/table-editor/${row.table_name}`);
                                                                }}
                                                            >
                                                                Edit
                                                            </button>
                                                        </td>
                                                    </tr>
                                                );
                                            })}
                                        </tbody>
                                    </table>
                                    <p className="table-info">
                                        Showing {tableData.data.slice(0, 10).length} of {tableData.pagination?.total || tableData.data.length} rows
                                    </p>
                                </div>
                            ) : (
                                <p>No data available for this table.</p>
                            )}
                        </div>
                    </div>
                )}

                <div className="management-card">
                    <h3>🔍 Data Quality</h3>
                    <div className="card-content">
                        <p>Check and improve data quality</p>
                        <button className="btn-primary" onClick={loadTables}>Refresh Tables</button>
                    </div>
                </div>

                <div className="management-card">
                    <h3>🧪 Material Tests</h3>
                    <div className="card-content">
                        <p>Create and manage material test records</p>
                        <button className="btn-primary" onClick={() => navigate('/material-tests')}>Open Tests Table</button>
                    </div>
                </div>
            </div>
        </div>
    );
};

export default DataManagement;