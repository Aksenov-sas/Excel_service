import React, { useState, useCallback, useEffect } from 'react';
import { useDropzone } from 'react-dropzone';
import { useNavigate } from 'react-router-dom';
import ApiClient from '../../utils/api';
import '../../styles/components.css'; // Правильный путь

const ExcelProcessor = () => {
    const navigate = useNavigate();
    const [uploading, setUploading] = useState(false);
    const [uploadError, setUploadError] = useState(null);
    const [recentFiles, setRecentFiles] = useState([]);
    const [selectedFile, setSelectedFile] = useState(null);
    const [tableData, setTableData] = useState(null);
    const [loadingData, setLoadingData] = useState(false);

    // Handle file upload with drag and drop
    const onDrop = useCallback(async (acceptedFiles) => {
        if (acceptedFiles && acceptedFiles.length > 0) {
            const file = acceptedFiles[0];
            setUploading(true);
            setUploadError(null);

            try {
                const response = await ApiClient.uploadFile(file);
                console.log('Upload successful:', response);
                
                // Refresh recent files list after successful upload
                fetchRecentFiles();
            } catch (error) {
                console.error('Upload failed:', error);
                setUploadError(error.message || 'Upload failed');
            } finally {
                setUploading(false);
            }
        }
    }, []);

    const { getRootProps, getInputProps, isDragActive } = useDropzone({
        onDrop,
        accept: {
            'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet': ['.xlsx'],
            'application/vnd.ms-excel': ['.xls'],
            'text/csv': ['.csv']
        }
    });

    // Fetch recent files
    const fetchRecentFiles = async () => {
        try {
            const response = await ApiClient.getTables();
            // The backend returns data in the format {tables: [...]}
            setRecentFiles(response.tables || []);
        } catch (error) {
            console.error('Failed to fetch recent files:', error);
            // Don't show fallback data, only real data
            setRecentFiles([]);
        }
    };

    // Load recent files on component mount
    useEffect(() => {
        fetchRecentFiles();
    }, []);

    // Fetch table data when a file is selected
    const loadTableData = async (tableName) => {
        setLoadingData(true);
        try {
            const response = await ApiClient.getTableData(tableName);
            setTableData(response);
        } catch (error) {
            console.error('Failed to load table data:', error);
        } finally {
            setLoadingData(false);
        }
    };

    const handleFileClick = (file) => {
        setSelectedFile(file);
        loadTableData(file.table_name);
    };



    return (
        <div className="page-content">
            <header className="page-header">
                <h1>Обработчик Excel</h1>
                <p>Загрузка и обработка Excel-файлов</p>
            </header>

            <div className="upload-section">
                <div {...getRootProps()} className={`upload-area ${isDragActive ? 'drag-active' : ''}`}>
                    <input {...getInputProps()} />
                    <div className="upload-icon">📊</div>
                    <h3>{isDragActive ? 'Перетащите файлы сюда' : 'Перетащите Excel-файлы сюда'}</h3>
                    <p>или нажмите для выбора</p>
                    {uploading && <p>Загрузка...</p>}
                    {uploadError && <p className="error-message">{uploadError}</p>}
                </div>
                {selectedFile && !uploading && !loadingData && (
                    <div className="upload-actions">
                        <button 
                            className="btn-primary" 
                            onClick={() => navigate(`/table-editor/${selectedFile.table_name}`)}
                        >
                            Edit Table in Fullscreen
                        </button>
                    </div>
                )}
            </div>

            <div className="recent-files">
                <h3>Recent Files</h3>
                <div className="files-list">
                    {recentFiles.map(file => (
                        <div 
                            key={file.id || file.table_name} 
                            className={`file-item ${selectedFile?.table_name === file.table_name ? 'selected' : ''}`}
                            onClick={() => handleFileClick(file)}
                        >
                            <span className="file-icon">📄</span>
                            <span className="file-name">{file.original_name || file.filename || file.table_name}</span>
                            <span className="file-size">{file.row_count ? `${file.row_count} rows` : ''}</span>
                            <span className="file-date">{file.created_at ? new Date(file.created_at).toLocaleDateString() : (file.CreatedAt ? new Date(file.CreatedAt).toLocaleDateString() : '')}</span>
                        </div>
                    ))}
                </div>
            </div>

            {selectedFile && tableData && (
                <div className="table-data-section">
                    <h3>Данные таблицы: {selectedFile.original_name || selectedFile.table_name}</h3>
                    {loadingData ? (
                        <p>Загрузка данных таблицы...</p>
                    ) : (
                        <div className="table-container">
                            {tableData.data && tableData.data.length > 0 ? (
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
                                                            console.error('Ошибка при разборе данных первой строки для заголовков:', e);
                                                            headers = { raw_data: 'Сырые данные' };
                                                        }
                                                    } else {
                                                        headers = firstRow.row_data || {};
                                                    }
                                                    return Object.keys(headers).map(key => <th key={key}>{key}</th>);
                                                })()
                                            }
                                            <th>Версия</th>
                                            <th>Создано</th>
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
                                                    console.error('Ошибка при разборе row_data:', e);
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
                                                    <td>{row.version}</td>
                                                    <td>{new Date(row.created_at).toLocaleString()}</td>
                                                    <td className="table-actions">
                                                        <button 
                                                            className="action-btn small" 
                                                            onClick={() => navigate(`/table-editor/${selectedFile.table_name}`)}
                                                        >
                                                            Редактировать таблицу
                                                        </button>
                                                    </td>
                                                </tr>
                                            );
                                        })}
                                    </tbody>
                                </table>
                            ) : (
                                <p>Нет доступных данных</p>
                            )}
                        </div>
                    )}
                </div>
            )}
        </div>
    );
};

export default ExcelProcessor;