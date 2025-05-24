import React from "react";
import { getProjectsContent } from "../content/ProjectContent";
import MyContentCompound from "../ui/MyContentCompound";

function ProjectComponent({ searchEmb }) {
    const content = getProjectsContent();
    const maxCompounds = content.length;
    const stubTimeline = false;

    return (
        <ol className="relative border-s border-gray-500">                  
            {content.map( (compound, index) => <MyContentCompound key={index} {...{index, maxCompounds, stubTimeline, compound, searchEmb}} />)}
        </ol>
    );
}

export default ProjectComponent;