import React from "react";
import { getProjectsContent } from "../content/ProjectContent";
import MyContentCompound from "../ui/MyContentCompound";

function ProjectComponent() {
    const content = getProjectsContent();


    return (
    <>
        <ol className="relative border-s border-gray-500">                  
            <li className=" ms-4">
                {content.map( (value, index) => <MyContentCompound key={index} {...value} />)}
                <div className="absolute w-3 h-3 bg-blue-500 rounded-full -start-1.5 border border-stone-50"/>
            </li>
        </ol>
    </>
    );
}

export default ProjectComponent;